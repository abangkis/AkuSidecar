package xcollector

import (
	"context"
	"encoding/json"
	"net/url"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/xaccount"
)

// CheckHome runs one independent batch. The reader transport, when available,
// must belong to the main profile owner. Never open or navigate a reader tab.
func (m Manager) CheckHome(ctx context.Context, reader appshell.CaptureProtocol, probe xaccount.Probe) (AccountResult, error) {
	result := AccountResult{RunID: domain.NewID("x_batch"), Outcome: "unverified", Reader: "not_observed", Collector: "not_observed"}
	err := m.run(ctx, func(batch context.Context, w *appshell.Window) error {
		check, cancel := context.WithTimeout(batch, 30*time.Second)
		defer cancel()
		readerResult := make(chan xaccount.Observation, 1)
		go func() { readerResult <- observeHome(check, reader, nil, "", probe) }()
		c := observeHome(check, w.CaptureProtocol(), &result.Navigation, "https://x.com/home", probe)
		r := <-readerResult
		result.Reader, result.Collector, result.Outcome = r.State, c.State, xaccount.Compare(r, c)
		return nil
	})
	if err != nil {
		result.Outcome = "unverified"
	}
	return result, err
}

// CheckReader checks a Home page already opened through the reader's normal
// open_source action. No collector or new reader navigation is needed.
func CheckReader(ctx context.Context, reader appshell.CaptureProtocol, probe xaccount.Probe) AccountResult {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	result := AccountResult{RunID: domain.NewID("x_reader"), Outcome: "unverified", Collector: "not_requested"}
	r := observeHome(ctx, reader, nil, "", probe)
	result.Reader = r.State
	if r.IsIdentified() {
		result.Outcome = "verified"
	}
	return result
}

func observeHome(ctx context.Context, pipe appshell.CaptureProtocol, nav *HomeNavigation, homeURL string, probe xaccount.Probe) xaccount.Observation {
	if pipe == nil {
		return xaccount.Observation{State: "reader_transport_unavailable"}
	}
	var target struct{ TargetID string }
	if nav != nil {
		nav.Phase = "create_target"
		raw, err := pipe.Call(ctx, "Target.createTarget", map[string]string{"url": "about:blank"}, "")
		if err != nil || json.Unmarshal(raw, &target) != nil || target.TargetID == "" {
			return xaccount.Observation{State: "home_open_failed"}
		}
	} else {
		raw, err := pipe.Call(ctx, "Target.getTargets", nil, "")
		var list struct {
			TargetInfos []struct{ TargetID, Type, URL string }
		}
		if err != nil || json.Unmarshal(raw, &list) != nil {
			return xaccount.Observation{State: "reader_transport_unavailable"}
		}
		for _, t := range list.TargetInfos {
			u, err := url.Parse(t.URL)
			if err != nil || t.Type != "page" || u.Scheme != "https" || u.Host != "x.com" || u.Path != "/home" {
				continue
			}
			if target.TargetID != "" {
				return xaccount.Observation{State: "reader_home_ambiguous"}
			}
			target.TargetID = t.TargetID
		}
		if target.TargetID == "" {
			return xaccount.Observation{State: "reader_home_not_open"}
		}
	}
	if nav != nil {
		nav.Phase = "attach"
	}
	raw, err := pipe.Call(ctx, "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, "")
	var attached struct{ SessionID string }
	if err != nil || json.Unmarshal(raw, &attached) != nil || attached.SessionID == "" {
		return xaccount.Observation{State: "home_attach_failed"}
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = pipe.Call(cleanup, "Target.detachFromTarget", map[string]string{"sessionId": attached.SessionID}, "")
	}()
	if nav != nil {
		nav.Phase = "navigate"
		raw, err := pipe.Call(ctx, "Page.navigate", map[string]string{"url": homeURL}, attached.SessionID)
		var reply struct{ FrameID, ErrorText string }
		if err != nil || json.Unmarshal(raw, &reply) != nil || reply.FrameID == "" {
			return xaccount.Observation{State: "home_open_failed"}
		}
		nav.BrowserCode = navigationCode(reply.ErrorText)
		nav.Phase = "observe_document"
		defer readHomeNavigation(ctx, pipe, attached.SessionID, nav)
	}
	if probe == nil {
		return xaccount.Observation{State: "identity_probe_unavailable"}
	}
	return probe(ctx, pipe, attached.SessionID)
}
