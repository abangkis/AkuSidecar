//go:build windows

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func authJourneyPath(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", errors.New("missing")
	}
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(absolute)
	if err != nil || !info.IsDir() && name != "AKU_AUTH_JOURNEY_CHROME" {
		return "", errors.New("unavailable")
	}
	if name == "AKU_AUTH_JOURNEY_CHROME" && info.IsDir() {
		return "", errors.New("not a file")
	}
	return absolute, nil
}

func waitForAuthJourneyBridge(ctx context.Context, e *engine.Engine, source domain.Source) error {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		status := e.BridgeStatus()
		if status.Compatible && status.Actual != nil {
			for _, access := range status.Actual.SourceAccess.Sources {
				if access.Source == string(source) && access.PermissionGranted && access.ScriptRegistered && access.Ready {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func waitForAuthJourneyHostCapabilities(ctx context.Context, s *Server) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if s.SplitCaptureReplacementReadiness(ctx) == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func reloadAuthJourneyBridge(ctx context.Context, state *store.Store, e *engine.Engine) error {
	token, err := state.BridgeToken(ctx)
	if err != nil {
		return errors.New("fixture token unavailable")
	}
	return reloadAuthJourneyControl(ctx, "http://127.0.0.1:11122", token, e.Epoch())
}

// Follow the existing UI maintenance protocol: create, claim, relay, verify.
// The real Bridge accepts the delivered action; this helper never accepts it.
func reloadAuthJourneyControl(ctx context.Context, endpoint, token, epoch string) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	request := func(method, path string, body any, expected int, value any) error {
		stage := "verify"
		switch path {
		case "/api/operations/bridge/actions/reload-self":
			stage = "create"
		case "/api/operations/bridge/actions/next":
			stage = "claim"
		case "/api/split-capture/actions":
			stage = "relay"
		}
		var payload []byte
		if body != nil {
			var err error
			payload, err = json.Marshal(body)
			if err != nil {
				return err
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Aku-Bridge-Token", token)
		req.Header.Set("X-Aku-Bridge-Contract", domain.BridgeContractVersion)
		req.Header.Set("X-Aku-Split-Epoch", epoch)
		resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
		if err != nil {
			return errors.New("reload control request failed")
		}
		defer resp.Body.Close()
		if resp.StatusCode != expected {
			return fmt.Errorf("reload %s rejected: HTTP %d", stage, resp.StatusCode)
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 128*1024)).Decode(value); err != nil {
			return errors.New("reload control response invalid")
		}
		return nil
	}
	var created struct {
		Action engine.ReloadAction `json:"action"`
	}
	if err := request(http.MethodPost, "/api/operations/bridge/actions/reload-self", map[string]any{
		"requestId": domain.NewID("source_handoff_reload"),
		"actor":     map[string]string{"actorType": "user", "actorId": "authorized-source-handoff-fixture"},
		"reason":    "explicitly authorized single Bridge reload for authenticated source handoff qualification",
	}, http.StatusAccepted, &created); err != nil {
		return err
	}
	if created.Action.ID == "" || created.Action.Status != "pending" {
		return errors.New("reload action was not created")
	}
	var delivered struct {
		Action engine.ReloadAction `json:"action"`
	}
	if err := request(http.MethodGet, "/api/operations/bridge/actions/next", nil, http.StatusOK, &delivered); err != nil {
		return err
	}
	if delivered.Action.ID != created.Action.ID || delivered.Action.Status != "delivered" {
		return errors.New("reload action claim did not match")
	}
	var result splitActionResult
	if err := request(http.MethodPost, "/api/split-capture/actions", map[string]string{"type": "reload_self", "actionId": created.Action.ID}, http.StatusOK, &result); err != nil {
		return err
	}
	if !result.OK {
		return errors.New("reload control request rejected")
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		var observed struct {
			Action engine.ReloadAction `json:"action"`
		}
		if err := request(http.MethodGet, "/api/operations/bridge/actions/"+neturl.PathEscape(created.Action.ID), nil, http.StatusOK, &observed); err != nil {
			return err
		}
		if observed.Action.ID != created.Action.ID {
			return errors.New("reload verification identity changed")
		}
		if observed.Action.Status == "failed" {
			return errors.New("reload verification failed")
		}
		if observed.Action.Status == "completed" {
			if observed.Action.HeartbeatObservedAt == nil || observed.Action.ObservedBuildID != engine.ExpectedBridgeBuildID {
				return errors.New("reload expected heartbeat missing")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func waitForAuthJourneyRuntime(ctx context.Context, c *collection.Coordinator, driver string, generation uint64) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		status := c.Status()
		if status.Effective == driver && status.Generation == generation && !status.Pending && status.State == captureruntime.Ready {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func waitForAuthJourneyBrowserBorrow(ctx context.Context, c *collection.Coordinator, generation uint64) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		status := c.Status()
		if status.Effective == "browser" && status.Requested == "headless" && status.Generation == generation && status.State == captureruntime.Ready {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

type authJourneyTarget struct {
	ID     string `json:"targetId"`
	Type   string `json:"type"`
	URL    string `json:"url"`
	Opener string `json:"openerId"`
}

func authJourneyTargets(ctx context.Context, protocol appshell.CaptureProtocol) ([]authJourneyTarget, error) {
	raw, err := protocol.Call(ctx, "Target.getTargets", nil, "")
	var result struct {
		TargetInfos []authJourneyTarget `json:"targetInfos"`
	}
	if err != nil || json.Unmarshal(raw, &result) != nil {
		return nil, errors.New("target inventory unavailable")
	}
	return result.TargetInfos, nil
}

func authJourneyWindowID(ctx context.Context, protocol appshell.CaptureProtocol, targetID string) (int, error) {
	raw, err := protocol.Call(ctx, "Browser.getWindowForTarget", map[string]any{"targetId": targetID}, "")
	var result struct {
		WindowID int `json:"windowId"`
	}
	if err != nil || json.Unmarshal(raw, &result) != nil || result.WindowID == 0 {
		return 0, errors.New("native window identity unavailable")
	}
	return result.WindowID, nil
}

func authJourneySourceHost(source domain.Source, raw string) bool {
	u, err := neturl.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch source {
	case domain.SourceInstagram:
		return u.Hostname() == "www.instagram.com" || u.Hostname() == "instagram.com"
	case domain.SourceLinkedIn:
		return u.Hostname() == "www.linkedin.com" || u.Hostname() == "linkedin.com"
	default:
		return false
	}
}

func findNewAuthJourneySourceWindow(ctx context.Context, protocol appshell.CaptureProtocol, hostURL string, source domain.Source, actionID string, baseline map[string]bool) (string, int, error) {
	// The action ID identifies an exact successfully prepared action in the local
	// ledger. The caller snapshots target IDs before dispatch and passes the
	// source action's browser generation; no unrelated page can be adopted.
	if actionID == "" {
		return "", 0, errors.New("source action identity unavailable")
	}
	infos, err := authJourneyTargets(ctx, protocol)
	if err != nil {
		return "", 0, err
	}
	var candidate authJourneyTarget
	for _, info := range infos {
		if info.Type != "page" || baseline[info.ID] || info.URL == hostURL || !authJourneySourceHost(source, info.URL) {
			continue
		}
		// Only a newly-created page whose URL is one of the requested source's
		// native host family is eligible. The caller-side baseline check below
		// rejects old pages as well as ambiguous candidates.
		if candidate.ID != "" {
			return "", 0, errors.New("multiple new source page candidates")
		}
		candidate = info
	}
	if candidate.ID == "" {
		return "", 0, errors.New("new source page was not found")
	}
	windowID, err := authJourneyWindowID(ctx, protocol, candidate.ID)
	if err != nil {
		return "", 0, err
	}
	hostMatches := 0
	pageCount := 0
	for _, info := range infos {
		if info.Type != "page" {
			continue
		}
		id, idErr := authJourneyWindowID(ctx, protocol, info.ID)
		if idErr != nil {
			return "", 0, errors.New("page window inventory is ambiguous")
		}
		if id == windowID {
			pageCount++
			if info.URL == hostURL {
				hostMatches++
			}
		}
	}
	if pageCount != 1 || hostMatches != 0 {
		return "", 0, errors.New("source target does not occupy a unique single-page window")
	}
	return candidate.ID, windowID, nil
}

func waitForAuthJourneySourceWindow(ctx context.Context, protocol appshell.CaptureProtocol, hostURL string, source domain.Source, actionID, preparedTargetID string, baseline map[string]bool) (string, int, error) {
	if preparedTargetID == "" || baseline[preparedTargetID] {
		return "", 0, errors.New("prepared source target identity missing or preexisting")
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		id, window, err := findNewAuthJourneySourceWindow(ctx, protocol, hostURL, source, actionID, baseline)
		if err == nil {
			if id != preparedTargetID {
				return "", 0, errors.New("source target did not match prepared action")
			}
			return id, window, nil
		}
		// Only the not-yet-committed navigation is retryable. Ambiguous or
		// changed ownership remains a terminal rejection.
		if err.Error() != "new source page was not found" {
			return "", 0, err
		}
		select {
		case <-ctx.Done():
			return "", 0, errors.New("prepared source navigation did not commit within bound")
		case <-ticker.C:
		}
	}
}

func waitForAuthJourneyLifetimeBlock(ctx context.Context, containment appshell.CaptureContainment) error {
	checker, ok := containment.(interface{ ReplacementReadiness(context.Context) error })
	if !ok {
		return errors.New("native lifetime checker unavailable")
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		err := checker.ReplacementReadiness(ctx)
		if err != nil && strings.Contains(err.Error(), "native interactive window is still open") {
			return nil
		}
		if err != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func waitForAuthJourneyBlockedAutoReturn(ctx context.Context, coordinator *collection.Coordinator) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		status := coordinator.Status()
		if status.Effective == "browser" && status.Requested == "headless" && status.Generation == 3 &&
			status.ActiveLeases == 0 && strings.Contains(status.Failure, "native interactive window is still open") {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func closeAuthJourneySourceTarget(ctx context.Context, protocol appshell.CaptureProtocol, targetID string, windowID int, hostURL string, source domain.Source) error {
	infos, err := authJourneyTargets(ctx, protocol)
	if err != nil {
		return err
	}
	found := 0
	targetWindow := 0
	for _, info := range infos {
		if info.ID == targetID && info.Type == "page" && authJourneySourceHost(source, info.URL) {
			found++
			targetWindow, err = authJourneyWindowID(ctx, protocol, info.ID)
			if err != nil {
				return errors.New("exact source window identity changed")
			}
		}
		id, idErr := authJourneyWindowID(ctx, protocol, info.ID)
		if idErr != nil && info.Type == "page" {
			return errors.New("page window identity changed")
		}
		if id == windowID && (info.ID != targetID || info.URL == hostURL) {
			return errors.New("source window acquired another page; refusing close")
		}
	}
	if found != 1 || targetWindow != windowID {
		return errors.New("exact source target identity changed")
	}
	closed, err := protocol.Call(ctx, "Target.closeTarget", map[string]any{"targetId": targetID}, "")
	var result struct {
		Success bool `json:"success"`
	}
	if err != nil || json.Unmarshal(closed, &result) != nil || !result.Success {
		return errors.New("exact source target close was rejected")
	}
	return nil
}

func captureAuthJourneyTarget(ctx context.Context, coordinator *collection.Coordinator, source domain.Source, targetURL string) (string, error) {
	observation, err := coordinator.Capture(ctx, source, map[string]any{
		"pageUrl": targetURL, "scrolls": 0, "maxScrolls": 0, "maxPosts": 1,
		"maxBlocksPerSnapshot": 1, "sourceHydrationTimeoutMs": 8000, "captureTimeoutMs": 30000,
	})
	if err != nil {
		return "", err
	}
	want := domain.NativeIdentityFromPermalink(source, targetURL)
	for _, snapshot := range observation.Snapshots {
		for _, block := range snapshot.Blocks {
			canonical, ok := domain.CanonicalSourceURL(source, block.Permalink)
			if ok && canonical == targetURL && domain.NormalizeNativeIdentity(source, block.PlatformID) == want {
				return domain.NormalizeNativeIdentity(source, block.PlatformID), nil
			}
		}
	}
	return "", errors.New("exact native identity was not observed")
}

func assertAuthJourneyCaptureError(t *testing.T, err error) {
	t.Helper()
	var typed *workerprotocol.CaptureError
	if errors.As(err, &typed) && typed.Code == "login_required" {
		t.Fatal("headless capture reported login_required; authenticated source context did not survive handoff")
	}
	t.Fatal("headless native target capture failed")
}
