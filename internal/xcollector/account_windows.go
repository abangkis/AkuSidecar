package xcollector

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type observation struct{ state, id string }

var accountID = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

// Inspect only the rendered Home document and its first-party current-user fields.
// A profile link, an author, or a page that merely loaded supplies no identity.
const homeAccountExpression = `(() => {
  if (document.documentURI.startsWith('chrome-error:')) return {state:'browser_error'};
  if (location.origin !== 'https://x.com') return {state:'other_page'};
  if (['/login','/i/flow/login'].includes(location.pathname)) return {state:'sign_in_required'};
  if (location.pathname !== '/home') return {state:'other_page'};
  if (document.querySelector('input[autocomplete="current-password"],input[autocomplete="username"]')) return {state:'sign_in_required'};
  const own = (obj, key) => obj && Object.getOwnPropertyDescriptor(obj,key)?.value;
  const bootstrap = own(window,'__INITIAL_STATE__');
  const session = own(bootstrap,'session');
  const ids = ['user_id_str','user_id'].map(k => own(session,k)).filter(v => v !== undefined);
  const auth = ['authenticated','isAuthenticated','loggedIn'].map(k => own(session,k)).filter(v => v !== undefined);
  if (!ids.length || !ids.every(v => typeof v === 'string' && /^[1-9][0-9]{0,19}$/.test(v) && v === ids[0])
      || !auth.length || !auth.every(v => v === true)) return {state:'home_identity_unavailable'};
  const users = own(own(own(bootstrap,'entities'),'users'),'entities') || own(own(bootstrap,'users'),'entities');
  if (own(own(users,ids[0]),'id_str') !== ids[0]) return {state:'home_identity_unavailable'};
  return {state:'identified',id:ids[0]};
})()`

// CheckHome runs one independent batch. The reader transport, when available,
// must belong to the main profile owner. Never open or navigate a reader tab.
func (m Manager) CheckHome(ctx context.Context, reader appshell.CaptureProtocol) (AccountResult, error) {
	result := AccountResult{RunID: domain.NewID("x_batch"), Outcome: "unverified", Reader: "not_observed", Collector: "not_observed"}
	err := m.run(ctx, func(batch context.Context, w *appshell.Window) error {
		check, cancel := context.WithTimeout(batch, 30*time.Second)
		defer cancel()
		readerResult := make(chan observation, 1)
		go func() { readerResult <- observeHome(check, reader, nil, "") }()
		c := observeHome(check, w.CaptureProtocol(), &result.Navigation, "https://x.com/home")
		r := <-readerResult
		result.Reader, result.Collector, result.Outcome = r.state, c.state, compareAccounts(r, c)
		return nil
	})
	if err != nil {
		result.Outcome = "unverified"
	}
	return result, err
}

func compareAccounts(reader, collector observation) string {
	if reader.state != "identified" || collector.state != "identified" || !accountID.MatchString(reader.id) || !accountID.MatchString(collector.id) {
		return "unverified"
	}
	if reader.id != collector.id {
		return "account_mismatch"
	}
	return "verified"
}

func observeHome(ctx context.Context, pipe appshell.CaptureProtocol, nav *HomeNavigation, homeURL string) observation {
	if pipe == nil {
		return observation{state: "reader_transport_unavailable"}
	}
	var target struct{ TargetID string }
	if nav != nil {
		nav.Phase = "create_target"
		raw, err := pipe.Call(ctx, "Target.createTarget", map[string]string{"url": "about:blank"}, "")
		if err != nil || json.Unmarshal(raw, &target) != nil || target.TargetID == "" {
			return observation{state: "home_open_failed"}
		}
	} else {
		raw, err := pipe.Call(ctx, "Target.getTargets", nil, "")
		var list struct {
			TargetInfos []struct{ TargetID, Type, URL string }
		}
		if err != nil || json.Unmarshal(raw, &list) != nil {
			return observation{state: "reader_transport_unavailable"}
		}
		for _, t := range list.TargetInfos {
			u, err := url.Parse(t.URL)
			if err != nil || t.Type != "page" || u.Scheme != "https" || u.Host != "x.com" || u.Path != "/home" {
				continue
			}
			if target.TargetID != "" {
				return observation{state: "reader_home_ambiguous"}
			}
			target.TargetID = t.TargetID
		}
		if target.TargetID == "" {
			return observation{state: "reader_home_not_open"}
		}
	}
	if nav != nil {
		nav.Phase = "attach"
	}
	raw, err := pipe.Call(ctx, "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, "")
	var attached struct{ SessionID string }
	if err != nil || json.Unmarshal(raw, &attached) != nil || attached.SessionID == "" {
		return observation{state: "home_attach_failed"}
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
			return observation{state: "home_open_failed"}
		}
		nav.BrowserCode = navigationCode(reply.ErrorText)
		nav.Phase = "observe_document"
		defer readHomeNavigation(ctx, pipe, attached.SessionID, nav)
	}
	last := observation{state: "not_observed"}
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		raw, err := pipe.Call(ctx, "Runtime.evaluate", map[string]any{"expression": homeAccountExpression, "returnByValue": true}, attached.SessionID)
		var reply struct {
			Result struct{ Value struct{ State, ID string } }
		}
		if err == nil && json.Unmarshal(raw, &reply) == nil {
			v := reply.Result.Value
			switch v.State {
			case "identified":
				if accountID.MatchString(v.ID) {
					return observation{v.State, v.ID}
				}
			case "browser_error", "sign_in_required":
				return observation{state: v.State}
			case "other_page", "home_identity_unavailable":
				last = observation{state: v.State}
			}
		}
		select {
		case <-ctx.Done():
			return last
		case <-ticker.C:
		}
	}
}
