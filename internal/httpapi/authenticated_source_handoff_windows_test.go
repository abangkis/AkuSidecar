//go:build windows && legacy_headless && !without_legacy_headless

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/headless"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/store"
)

// TestAuthenticatedSourceHeadlessHandoffWindowsSmoke is an explicit operator
// fixture. The wrapper must first stop and drain the registered browser owner;
// this test then borrows the acknowledged existing profile only for one real
// source-open action and bounded headless capture. It never removes the profile.
func TestAuthenticatedSourceHeadlessHandoffWindowsSmoke(t *testing.T) {
	if os.Getenv("AKU_AUTH_JOURNEY_ACK_MIXED_UPDATE") == "1" || os.Getenv("AKU_AUTH_JOURNEY_ACK_FACEBOOK_RECAPTURE") == "1" {
		t.Skip("mixed Update authorization does not include a separate source-window cycle")
	}
	runAuthenticatedSourceFixture(t, false, false)
}

func TestAuthenticatedHybridUpdateWindowsSmoke(t *testing.T) {
	if os.Getenv("AKU_AUTH_JOURNEY_ACK_MIXED_UPDATE") != "1" {
		t.Skip("one mixed Update requires its own explicit operator acknowledgement")
	}
	runAuthenticatedSourceFixture(t, true, false)
}

func runAuthenticatedSourceFixture(t *testing.T, mixedUpdate, facebookRecapture bool) {
	if strings.TrimSpace(os.Getenv("AKU_AUTH_JOURNEY_RUNTIME")) == "" {
		for _, key := range []string{"AKU_AUTH_JOURNEY_CHROME", "AKU_AUTH_JOURNEY_BRIDGE", "AKU_AUTH_JOURNEY_PROFILE", "AKU_AUTH_JOURNEY_PROFILE_DIRECTORY", "AKU_AUTH_JOURNEY_SOURCE", "AKU_AUTH_JOURNEY_TARGET_URL", "AKU_AUTH_JOURNEY_ACK_PROFILE", "AKU_AUTH_JOURNEY_ACK_FOREGROUND", "AKU_AUTH_JOURNEY_ACK_BRIDGE_RELOAD", "AKU_AUTH_JOURNEY_ACK_MIXED_UPDATE", "AKU_AUTH_JOURNEY_ACK_FACEBOOK_RECAPTURE"} {
			if os.Getenv(key) != "" {
				t.Fatalf("%s requires AKU_AUTH_JOURNEY_RUNTIME", key)
			}
		}
		t.Skip("set AKU_AUTH_JOURNEY_RUNTIME and all authenticated journey inputs to run")
	}
	if os.Getenv("AKU_AUTH_JOURNEY_ACK_PROFILE") != "1" || os.Getenv("AKU_AUTH_JOURNEY_ACK_FOREGROUND") != "1" {
		t.Fatal("authenticated profile and possible source-window foreground require both explicit acknowledgements")
	}

	runtimeRoot, err := authJourneyPath("AKU_AUTH_JOURNEY_RUNTIME")
	if err != nil {
		t.Fatal("invalid staged runtime path")
	}
	chromePath, err := authJourneyPath("AKU_AUTH_JOURNEY_CHROME")
	if err != nil {
		t.Fatal("invalid registered Chrome path")
	}
	bridgePath, err := authJourneyPath("AKU_AUTH_JOURNEY_BRIDGE")
	if err != nil {
		t.Fatal("invalid registered Bridge path")
	}
	profile, err := authJourneyPath("AKU_AUTH_JOURNEY_PROFILE")
	if err != nil {
		t.Fatal("invalid existing profile path")
	}
	profileDirectory := strings.TrimSpace(os.Getenv("AKU_AUTH_JOURNEY_PROFILE_DIRECTORY"))
	if !appshell.ValidProfileDirectory(profileDirectory) {
		t.Fatal("registered Chrome profile directory is invalid")
	}
	profileInfo, err := os.Stat(profile)
	if err != nil || !profileInfo.IsDir() {
		t.Fatal("existing authenticated profile directory is unavailable")
	}
	selectedDirectory, err := appshell.ResolveProfileDirectory(profile)
	if err != nil || selectedDirectory != profileDirectory {
		t.Fatal("registered Local State selection does not match the supplied profile directory")
	}
	selectedInfo, err := os.Stat(filepath.Join(profile, profileDirectory))
	if err != nil || !selectedInfo.IsDir() {
		t.Fatal("selected authenticated subprofile is unavailable")
	}
	source := domain.Source(strings.ToLower(strings.TrimSpace(os.Getenv("AKU_AUTH_JOURNEY_SOURCE"))))
	if facebookRecapture {
		if source != domain.SourceFacebook || os.Getenv("AKU_AUTH_JOURNEY_ACK_FACEBOOK_RECAPTURE") != "1" || strings.TrimSpace(os.Getenv("AKU_AUTH_JOURNEY_TARGET_URL")) != "" {
			t.Fatal("Facebook Recapture requires its explicit acknowledgement and a fresh target")
		}
	} else if source != domain.SourceInstagram && source != domain.SourceLinkedIn {
		t.Fatal("source must be instagram or linkedin")
	}
	targetURL, ok := domain.CanonicalSourceURL(source, os.Getenv("AKU_AUTH_JOURNEY_TARGET_URL"))
	if !mixedUpdate && !facebookRecapture && (!ok || targetURL != strings.TrimSpace(os.Getenv("AKU_AUTH_JOURNEY_TARGET_URL"))) {
		t.Fatal("target URL must be a canonical native post URL for the selected source")
	}

	origin, err := bridgeExtensionOrigin(bridgePath)
	if err != nil {
		t.Fatal("registered Bridge identity is unavailable")
	}
	options := headless.Options{
		Node: filepath.Join(runtimeRoot, "node.exe"), Worker: filepath.Join(runtimeRoot, "worker.mjs"),
		Pin: filepath.Join(runtimeRoot, "node.pin.json"), Chrome: chromePath,
		Profile: profile, ProfileDirectory: profileDirectory, BridgePath: bridgePath,
	}
	if err := headless.Validate(options); err != nil {
		t.Fatal("staged headless runtime validation failed")
	}

	timeout := 150 * time.Second
	if mixedUpdate {
		timeout = 360 * time.Second
	}
	if facebookRecapture {
		timeout = 480 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	probe, err := net.Listen("tcp", "127.0.0.1:11122")
	if err != nil {
		t.Fatal("127.0.0.1:11122 is occupied; refusing to launch Chrome")
	}
	_ = probe.Close()

	_, sourceFile, _, found := runtime.Caller(0)
	if !found {
		t.Fatal("project-local artifact root is unavailable")
	}
	projectRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	artifactRoot := filepath.Join(projectRoot, "build", "authenticated-source-handoff")
	if err := os.MkdirAll(artifactRoot, 0700); err != nil {
		t.Fatal("project-local fixture directory is unavailable")
	}
	dbDir, err := os.MkdirTemp(artifactRoot, "isolated-db-")
	if err != nil {
		t.Fatal("isolated database directory could not be created")
	}
	t.Cleanup(func() { _ = os.RemoveAll(dbDir) })
	state, err := store.Open(filepath.Join(dbDir, "fixture.db"), domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true))
	if err != nil {
		t.Fatal("isolated fixture database could not be opened")
	}
	cfg := config.Config{
		Server:              config.ServerConfig{Host: "127.0.0.1", Port: 11122},
		Bridge:              config.BridgeConfig{TrustedExtensionOrigins: []string{origin}},
		WindowsCaptureSplit: true,
	}
	logger := log.New(io.Discard, "", 0)
	e := engine.New(state, reasoning.Deterministic{}, cfg, logger)
	s, err := New(cfg, state, e, logger)
	if err != nil {
		_ = state.Close()
		t.Fatal("isolated fixture server could not be created")
	}
	if err := s.RequireHostOnlyRetirement(); err != nil {
		_ = state.Close()
		t.Fatal("host-only capture retirement could not be required")
	}
	var manager *captureruntime.Manager
	t.Cleanup(func() {
		if manager != nil {
			manager.Terminate()
		}
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer stopCancel()
		_ = s.Stop(stopCtx)
		_ = state.Close()
	})
	address, err := s.Start()
	if err != nil || address.String() != "127.0.0.1:11122" {
		t.Fatal("fixture server did not bind the product loopback address")
	}

	launchURL, err := s.SplitCaptureLaunchURL("http://127.0.0.1:11122")
	if err != nil {
		t.Fatal("capture-host capability URL could not be created")
	}
	window, err := appshell.Launch(ctx, appshell.LaunchOptions{
		Executable: chromePath, ExtensionPath: bridgePath, UserDataDir: profile,
		URL: launchURL, StartMinimized: true, PrivateCDP: true,
		ExtraArgs: []string{"--start-minimized", "--profile-directory=" + profileDirectory},
	})
	if err != nil {
		t.Fatal("registered Chrome capture owner could not be launched")
	}
	containment, err := window.StartCaptureContainment(logger)
	if err != nil {
		window.Terminate()
		t.Fatal("capture window ownership could not be established")
	}
	sourceLifetime, ok := containment.(interface {
		PrepareSourceWindowLifetime(context.Context, string) error
	})
	if !ok {
		window.Terminate()
		t.Fatal("capture containment cannot track source windows")
	}
	s.SetSplitSourceWindowPreparation(sourceLifetime.PrepareSourceWindowLifetime)
	manager, err = captureruntime.New(window)
	if err != nil {
		window.Terminate()
		t.Fatal("capture process manager could not be created")
	}
	if err := e.AttachCaptureRuntime(ctx, manager); err != nil {
		t.Fatal("engine could not attach the capture owner")
	}
	if err := s.SetSplitCaptureRuntime(manager); err != nil {
		t.Fatal("split server could not attach the capture owner")
	}
	if err := window.SetCaptureHandoff(s.CloseSplitCaptureHost); err != nil {
		t.Fatal("scoped capture-host retirement could not be attached")
	}
	if err := initializeBridgeSmokeCaptureHost(ctx, window.CaptureProtocol(), launchURL); err != nil {
		t.Fatal("capture host could not be initialized")
	}
	if err := manager.SetTransitionReadiness(func(checkCtx context.Context) error {
		if manager.Snapshot().Driver == "headless" {
			return checkCtx.Err()
		}
		return s.SplitCaptureReplacementReadiness(checkCtx)
	}); err != nil {
		t.Fatal("authenticated capture readiness guard could not be attached")
	}

	var coordinator *collection.Coordinator
	var borrowedWindow *appshell.Window
	var borrowedContainment appshell.CaptureContainment
	var borrowedHostURL string
	var baselineTargetIDs map[string]bool
	var preparedSourceMu sync.Mutex
	var preparedSourceID string
	var preparedSourceTargetID string
	launch := func(nextCtx context.Context, mode string, generation uint64) (captureruntime.Process, error) {
		if err := s.RotateSplitCapture(); err != nil {
			return nil, err
		}
		if mode == "headless" {
			return headless.Launch(nextCtx, options)
		}
		if mode != "browser" {
			return nil, errors.New("unsupported fixture capture mode")
		}
		url, err := s.SplitCaptureLaunchURL("http://127.0.0.1:11122")
		if err != nil {
			return nil, err
		}
		headed, err := appshell.Launch(nextCtx, appshell.LaunchOptions{
			Executable: chromePath, ExtensionPath: bridgePath, UserDataDir: profile,
			URL: url, StartMinimized: true, PrivateCDP: true,
			ExtraArgs: []string{"--start-minimized", "--profile-directory=" + profileDirectory},
		})
		if err != nil {
			return headed, err
		}
		if err := headed.SetCaptureHandoff(s.CloseSplitCaptureHost); err != nil {
			return headed, err
		}
		owner, err := headed.StartCaptureContainment(logger)
		if err != nil {
			return headed, err
		}
		tracked, ok := owner.(interface {
			PrepareSourceWindowLifetime(context.Context, string) error
		})
		if !ok {
			return headed, errors.New("source window lifetime tracking unavailable")
		}
		s.SetSplitSourceWindowPreparation(func(prepareCtx context.Context, marker string) error {
			if err := tracked.PrepareSourceWindowLifetime(prepareCtx, marker); err != nil {
				return err
			}
			const prefix = "AkuBrowser source split_"
			if !strings.HasPrefix(marker, prefix) {
				return errors.New("source marker identity invalid")
			}
			actionID := strings.TrimPrefix(marker, "AkuBrowser source ")
			// Bind the exact action's intent page before Bridge navigates it.
			// tabs.update acknowledges a navigation request, not its commit.
			infos, err := authJourneyTargets(prepareCtx, headed.CaptureProtocol())
			if err != nil {
				return err
			}
			intentURL := "http://127.0.0.1:11122/split-source-intent?id=" + neturl.QueryEscape(actionID)
			targetID := ""
			for _, info := range infos {
				if info.Type == "page" && info.URL == intentURL && !baselineTargetIDs[info.ID] {
					if targetID != "" {
						return errors.New("source intent target ambiguous")
					}
					targetID = info.ID
				}
			}
			if targetID == "" {
				return errors.New("exact source intent target unavailable")
			}
			preparedSourceMu.Lock()
			preparedSourceID = actionID
			preparedSourceTargetID = targetID
			preparedSourceMu.Unlock()
			return nil
		})
		borrowedWindow, borrowedContainment, borrowedHostURL = headed, owner, url
		if err := appshell.NavigateCaptureHost(nextCtx, headed.CaptureProtocol(), url); err != nil {
			return headed, err
		}
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		for {
			if s.SplitCaptureReplacementReadiness(nextCtx) == nil {
				infos, inventoryErr := authJourneyTargets(nextCtx, headed.CaptureProtocol())
				if inventoryErr != nil {
					return headed, errors.New("pre-action target inventory unavailable")
				}
				baselineTargetIDs = make(map[string]bool, len(infos))
				for _, info := range infos {
					baselineTargetIDs[info.ID] = true
				}
				return headed, nil
			}
			select {
			case <-nextCtx.Done():
				return headed, nextCtx.Err()
			case <-tick.C:
			}
		}
	}
	coordinator = collection.NewCoordinator(manager, launch, func() error { return headless.Validate(options) })
	e.AttachCollectionCoordinator(coordinator)
	coordinator.Start(ctx)

	if err := waitForAuthJourneyBridge(ctx, e, source); err != nil {
		t.Fatal("real Bridge source permission/readiness was not established")
	}
	if mixedUpdate {
		for _, required := range []domain.Source{domain.SourceX, domain.SourceFacebook, domain.SourceInstagram, domain.SourceLinkedIn} {
			if err := waitForAuthJourneyBridge(ctx, e, required); err != nil {
				t.Fatal("all four existing source permissions must be ready before the mixed Update")
			}
		}
	}
	// A permission heartbeat may come from an already registered background
	// worker. It does not prove that this new capture host negotiated retirement.
	capabilityCtx, capabilityCancel := context.WithTimeout(ctx, 10*time.Second)
	capabilityErr := waitForAuthJourneyHostCapabilities(capabilityCtx, s)
	capabilityCancel()
	if capabilityErr != nil && os.Getenv("AKU_AUTH_JOURNEY_ACK_BRIDGE_RELOAD") == "1" {
		// Use the product's authenticated Bridge control route exactly once.
		// No extension API is injected through CDP and no permission is granted.
		if err := reloadAuthJourneyBridge(ctx, state, e); err != nil {
			t.Fatalf("one explicitly authorized Bridge reload did not complete (%v)", err)
		}
		t.Log("authorized_bridge_reload_completed=true")
		reloadCtx, reloadCancel := context.WithTimeout(ctx, 20*time.Second)
		capabilityErr = waitForAuthJourneyHostCapabilities(reloadCtx, s)
		reloadCancel()
	}
	if capabilityErr != nil {
		s.splitCapture.mu.Lock()
		tracking, closeHost, hostOnly := s.splitCapture.sourceTrackingSupported, s.splitCapture.hostCloseSupported, s.splitCapture.hostOnlySupported
		s.splitCapture.mu.Unlock()
		t.Logf("bridge_heartbeat_ready=true source_tracking=%t capture_host_close=%t host_only_retirement=%t", tracking, closeHost, hostOnly)
		t.Fatal("capture-host handoff capabilities were not negotiated; no source window was opened")
	}
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal("isolated fixture settings could not be read")
	}
	settings.CollectionMode = "headless"
	settings.ActiveSources = []domain.Source{source}
	if mixedUpdate {
		// Deliberately put Facebook first: the frozen execution plan must reorder
		// it behind the headless batch without changing configured source order.
		settings.ActiveSources = []domain.Source{domain.SourceFacebook, domain.SourceX, domain.SourceInstagram, domain.SourceLinkedIn}
		settings.CaptureVisibility = "adaptive_fidelity"
		settings.MaxScrolls = 0
		settings.MaxItemsPerSource = 5
		settings.MaxItemsTotal = 20
		settings.AIDetectionEnabled = false
		settings.CalibrationEnabled = false
	}
	if facebookRecapture {
		settings.CaptureVisibility = "adaptive_fidelity"
		settings.MaxScrolls = 0
		settings.MaxItemsPerSource = 5
		settings.MaxItemsTotal = 5
		settings.AIDetectionEnabled = false
		settings.CalibrationEnabled = false
	}
	settingsPayload, err := json.Marshal(map[string]any{"settings": settings})
	if err != nil {
		t.Fatal("isolated headless settings could not be encoded")
	}
	settingsReq, err := http.NewRequestWithContext(ctx, http.MethodPut, "http://127.0.0.1:11122/api/settings", bytes.NewReader(settingsPayload))
	if err != nil {
		t.Fatal("isolated settings request could not be created")
	}
	settingsReq.Header.Set("Content-Type", "application/json")
	settingsResp, err := (&http.Client{Timeout: 8 * time.Second}).Do(settingsReq)
	if err != nil {
		t.Fatal("isolated headless settings could not be applied")
	}
	var settingsResult struct {
		Settings domain.Settings `json:"settings"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(settingsResp.Body, 128*1024)).Decode(&settingsResult)
	_ = settingsResp.Body.Close()
	if settingsResp.StatusCode != http.StatusOK || decodeErr != nil || settingsResult.Settings.CollectionMode != "headless" || len(settingsResult.Settings.ActiveSources) != len(settings.ActiveSources) || settingsResult.Settings.ActiveSources[0] != settings.ActiveSources[0] {
		t.Fatal("isolated Settings API did not persist the requested source and headless mode")
	}
	if err := waitForAuthJourneyRuntime(ctx, coordinator, "headless", 2); err != nil {
		t.Fatal("initial headless owner did not become ready")
	}
	if facebookRecapture {
		runAuthenticatedFacebookRecapture(t, ctx, state, e, coordinator, manager)
		return
	}
	if mixedUpdate {
		runAuthenticatedHybridUpdate(t, ctx, state, e, coordinator, manager)
		return
	}
	preHandoffID, err := captureAuthJourneyTarget(ctx, coordinator, source, targetURL)
	if err != nil {
		assertAuthJourneyCaptureError(t, err)
	}
	wantID := domain.NativeIdentityFromPermalink(source, targetURL)
	if wantID == "" || preHandoffID != wantID {
		t.Fatal("initial headless capture did not match the exact native post identity")
	}
	t.Log("initial_headless_generation=2 initial_native_identity=true")

	bridgeToken, err := state.BridgeToken(ctx)
	if err != nil {
		t.Fatal("fixture Bridge token is unavailable")
	}
	openSourceReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://127.0.0.1:11122/api/split-capture/actions", strings.NewReader(`{"type":"open_source","source":"`+string(source)+`"}`))
	if err != nil {
		t.Fatal("source-open action request could not be created")
	}
	openSourceReq.Header.Set("Content-Type", "application/json")
	openSourceReq.Header.Set("X-Aku-Bridge-Token", bridgeToken)
	openSourceReq.Header.Set("X-Aku-Bridge-Contract", domain.BridgeContractVersion)
	openSourceReq.Header.Set("X-Aku-Split-Epoch", e.Epoch())
	openSourceResp, err := (&http.Client{Timeout: 125 * time.Second}).Do(openSourceReq)
	if err != nil {
		t.Fatal("real Bridge source-open action did not complete")
	}
	var openSourceResult splitActionResult
	decodeErr = json.NewDecoder(io.LimitReader(openSourceResp.Body, 128*1024)).Decode(&openSourceResult)
	_ = openSourceResp.Body.Close()
	if openSourceResp.StatusCode != http.StatusOK || decodeErr != nil || !openSourceResult.OK {
		t.Fatal("real Bridge rejected the source-open action")
	}
	preparedSourceMu.Lock()
	actionID := preparedSourceID
	preparedTargetID := preparedSourceTargetID
	preparedSourceMu.Unlock()
	if actionID == "" {
		t.Fatal("source action did not complete its actual HWND lifetime preparation")
	}
	if borrowedWindow == nil || borrowedContainment == nil || manager.Snapshot().Driver != "browser" || manager.Snapshot().Generation != 3 {
		t.Fatal("source action did not borrow the next real browser generation")
	}
	if err := waitForAuthJourneyBrowserBorrow(ctx, coordinator, 3); err != nil {
		t.Fatal("interactive browser owner did not become ready")
	}
	t.Log("interactive_browser_generation=3 source_window_prepared=true")

	navigationCtx, navigationCancel := context.WithTimeout(ctx, 8*time.Second)
	pageTarget, sourceWindowID, err := waitForAuthJourneySourceWindow(navigationCtx, borrowedWindow.CaptureProtocol(), borrowedHostURL, source, actionID, preparedTargetID, baselineTargetIDs)
	navigationCancel()
	if err != nil {
		t.Fatalf("new source window could not be proven safe to close (%v)", err)
	}
	if err := waitForAuthJourneyLifetimeBlock(ctx, borrowedContainment); err != nil {
		t.Fatal("tracked live source HWND did not block automatic headless return")
	}
	if err := waitForAuthJourneyBlockedAutoReturn(ctx, coordinator); err != nil {
		t.Fatal("coordinator did not retain the browser owner after source action leases drained")
	}
	if err := closeAuthJourneySourceTarget(ctx, borrowedWindow.CaptureProtocol(), pageTarget, sourceWindowID, borrowedHostURL, source); err != nil {
		t.Fatal("exact source target could not be closed after ownership revalidation")
	}
	if err := waitForAuthJourneyRuntime(ctx, coordinator, "headless", 4); err != nil {
		t.Fatal("headless auto-return did not complete after natural source-window close")
	}

	second, secondErr := captureAuthJourneyTarget(ctx, coordinator, source, targetURL)
	if secondErr != nil {
		assertAuthJourneyCaptureError(t, secondErr)
	}
	if wantID == "" || second != wantID {
		t.Fatal("headless captures did not preserve the exact native post identity across handoff")
	}
	t.Logf("authenticated_source_handoff=true source=%s browser_generation=3 headless_generation=4 source_window_prepared=true live_window_blocked_return=true pre_and_post_native_identity=true capture_count=2", source)
}
