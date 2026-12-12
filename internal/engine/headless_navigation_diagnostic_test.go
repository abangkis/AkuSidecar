//go:build legacy_headless && !without_legacy_headless

package engine

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/headless"
)

func TestHeadlessNavigationDiagnosticPersistsOnRun(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node is required for the offline worker fixture")
	}
	binary, err := os.ReadFile(node)
	if err != nil {
		t.Fatal(err)
	}
	worker, err := filepath.Abs(filepath.Join("..", "collection", "headless", "worker", "worker.mjs"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pin := filepath.Join(dir, "node.pin.json")
	if err := os.WriteFile(pin, []byte(fmt.Sprintf(`{"protocol":1,"nodeSha256":"%x"}`, sha256.Sum256(binary))), 0600); err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(dir, "worker-fixture.mjs")
	if err := os.WriteFile(fixture, []byte(fmt.Sprintf(`
import { pathToFileURL } from 'node:url';
const { runWorker } = await import(pathToFileURL(%q).href);
const replies = [
  {kind:'terminal_redirect_response', errorText:'net::ERR_NAME_NOT_RESOLVED'},
  {kind:'unrelated_requests', errorText:'net::ERR_ABORTED https://private.example/?token=private'},
  {kind:'late_extra_info', errorText:'net::ERR_HTTP_RESPONSE_CODE_FAILURE'},
  {kind:'ambiguous_redirect_extra_info', errorText:'net::ERR_HTTP_RESPONSE_CODE_FAILURE'},
  {kind:'forbidden_response', errorText:'net::ERR_HTTP_RESPONSE_CODE_FAILURE'},
  {kind:'feed_document_not_ready'},
  {kind:'feed_verified_empty'},
  {kind:'feed_candidates_rejected'},
  {kind:'feed_zero_without_marker'},
  {kind:'feed_missing_readiness'},
  {kind:'feed_wrong_document'},
  {kind:'feed_unmatched_navigation'},
  {kind:'feed_stale_empty_marker'},
];
let listener;
let current;
let snapshotReads;
const emit = (method, params) => listener({method, params});
await runWorker({
  sourceAssetsImpl: async () => [{}, {}, {}],
  launchChromeImpl: async () => ({
    backend: 'headless_worker',
    on(callback) {
      if (listener) throw Error('previous navigation listener was not removed');
      listener = callback;
      return () => { listener = undefined; };
    },
    async navigate(url) {
      if (url !== 'https://x.com/home' || replies.length === 0) throw Error('unexpected fixture navigation');
      const {kind, errorText} = replies.shift();
      const page = {frameId:'main', loaderId:'current'};
      const request = (requestId, type, frameId, loaderId, headers = {}) =>
        emit('Network.requestWillBeSent', {type, requestId, frameId, loaderId, request:{url,headers}});
      const requestExtra = (requestId, headers) => emit('Network.requestWillBeSentExtraInfo', {
        requestId, headers: {...headers, Cookie:'private-cookie', Authorization:'private-auth'},
      });
      const fail = (requestId, type, errorText, signals) =>
        emit('Network.loadingFailed', {type, requestId, errorText, ...signals});
      const extra = (requestId, statusCode) => emit('Network.responseReceivedExtraInfo', {
        requestId, statusCode, headers:{'set-cookie':'private'},
      });
      current = kind;
      snapshotReads = 0;
      if (kind.startsWith('feed_')) {
        request('main-request', 'Document', 'main', kind === 'feed_unmatched_navigation' ? 'old-loader' : 'current');
        emit('Network.responseReceived', {...page, type:'Document', requestId:'main-request', response:{url,status:200}});
        return page;
      }
      request('script', 'Script', 'main', 'current');
      fail('script', 'Script', 'net::ERR_BLOCKED_BY_CLIENT');
      request('child', 'Document', 'child-frame', 'current');
      fail('child', 'Document', 'net::ERR_ABORTED');
      request('old', 'Document', 'main', 'old-loader');
      requestExtra('old', {'User-Agent':'HeadlessChrome/999'});
      extra('old', 503);
      fail('old', 'Document', 'net::ERR_CONNECTION_RESET');
      const redirectedUrl = 'https://private.example/?token=private';
      if (kind !== 'unrelated_requests') {
        if (kind === 'forbidden_response') {
          requestExtra('main-request', {'uSeR-aGeNt':'Mozilla/5.0 HeadlessChrome/157.0.0.0',
            'SEC-CH-UA':'"Chromium";v="157", "Not HeadlessChrome";v="99"'});
        }
        request('main-request', 'Document', 'main', 'current',
          kind === 'forbidden_response' || kind === 'ambiguous_redirect_extra_info'
            ? {'User-Agent':'Mozilla/5.0 Chrome/157.0.0.0'} : {});
      }
      if (kind === 'terminal_redirect_response' || kind === 'ambiguous_redirect_extra_info') {
        emit('Network.requestWillBeSent', {...page, type:'Document', requestId:'main-request',
          request:{url:redirectedUrl}, redirectResponse:{status:302}});
        requestExtra('main-request', {'User-Agent':'HeadlessChrome/999'});
        extra('main-request', 302);
      }
      if (kind === 'terminal_redirect_response') {
        emit('Network.responseReceived', {...page, type:'Document', requestId:'main-request',
          response:{url:redirectedUrl,status:403,headers:{'set-cookie':'private'}}});
        setImmediate(() => fail('main-request', 'Document', 'net::ERR_BLOCKED_BY_RESPONSE', {
          canceled:false, blockedReason:'corp-not-same-origin', rawDetail:'private',
        }));
      } else if (kind === 'forbidden_response') {
        emit('Network.responseReceived', {...page, type:'Document', requestId:'main-request',
          response:{url,status:403,headers:{'set-cookie':'private'}}});
        fail('main-request', 'Document', errorText);
      } else if (kind !== 'unrelated_requests') {
        fail('main-request', 'Document', errorText);
        setImmediate(() => extra('main-request', 429));
        if (kind === 'late_extra_info') {
          setImmediate(() => requestExtra('main-request', {'sec-ch-ua':'"HeadlessChrome";v="157"'}));
        }
      }
      return {...page, errorText};
    },
    async evaluate(expression) {
      if (!expression.includes('JSON.stringify(await globalThis.XHeadlessPoC.collect())')) return undefined;
      if (++snapshotReads > 1 && current === 'feed_stale_empty_marker') throw Error('Execution context was destroyed');
      const rejected = current === 'feed_candidates_rejected' ? 2 : 0;
      return JSON.stringify({
        url: current === 'feed_wrong_document' ? 'https://x.com/private/status/12345' : 'https://x.com/home',
        title: 'private title', posts: [], candidateCount: rejected, rejected,
        authenticatedUiObserved: true,
        documentReady: current === 'feed_missing_readiness' ? undefined : current !== 'feed_document_not_ready',
        xHomeFeed: {loading: false, structuralCandidates: rejected,
          explicitEmpty: ['feed_verified_empty', 'feed_missing_readiness', 'feed_wrong_document',
            'feed_unmatched_navigation', 'feed_stale_empty_marker'].includes(current)},
        sourceReadiness: rejected ? 'feed_empty' : undefined,
      });
    },
    async close() {},
  }),
});
`, worker)), 0600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	process, err := headless.Launch(ctx, headless.Options{
		Node: node, Pin: pin, Worker: fixture, Chrome: fixture,
		Profile: dir, ProfileDirectory: "Default", BridgePath: dir,
	})
	if process != nil {
		t.Cleanup(process.Terminate)
	}
	if err != nil {
		t.Fatal(err)
	}
	feedResult := func(outcome string, ready any, candidates float64) map[string]any {
		result := map[string]any{"outcome": outcome, "loading": false, "structuralCandidates": candidates, "rejected": candidates}
		if ready != nil {
			result["documentReady"] = ready
		}
		if outcome == "verified_empty" {
			result["explicitEmpty"] = true
		}
		return map[string]any{"xFeedResult": result}
	}
	for _, scenario := range []struct {
		name     string
		category string
		details  map[string]any
	}{
		{"terminal_redirect_response", "dns", map[string]any{
			"chromeErrorCode": "net::ERR_NAME_NOT_RESOLVED",
			"mainDocument": map[string]any{
				"state": "matched", "errorCode": "net::ERR_BLOCKED_BY_RESPONSE",
				"canceled": false, "blockedReason": "corp-not-same-origin",
				"httpStatus": float64(403), "httpStatusSource": "response_received",
			},
		}},
		{"unrelated_requests", "other", map[string]any{"mainDocument": map[string]any{"state": "not_observed"}}},
		{"late_extra_info", "other", map[string]any{
			"chromeErrorCode": "net::ERR_HTTP_RESPONSE_CODE_FAILURE",
			"mainDocument": map[string]any{"state": "matched", "errorCode": "net::ERR_HTTP_RESPONSE_CODE_FAILURE",
				"httpStatus": float64(429), "httpStatusSource": "extra_info",
				"clientHintsHeadless": true, "requestMetadataSource": "request_extra_info"},
		}},
		{"ambiguous_redirect_extra_info", "other", map[string]any{
			"chromeErrorCode": "net::ERR_HTTP_RESPONSE_CODE_FAILURE",
			"mainDocument": map[string]any{"state": "matched", "errorCode": "net::ERR_HTTP_RESPONSE_CODE_FAILURE",
				"httpStatusSource": "not_observed"},
		}},
		{"forbidden_response", "other", map[string]any{
			"chromeErrorCode": "net::ERR_HTTP_RESPONSE_CODE_FAILURE",
			"mainDocument": map[string]any{"state": "matched", "errorCode": "net::ERR_HTTP_RESPONSE_CODE_FAILURE",
				"httpStatus": float64(403), "httpStatusSource": "response_received",
				"userAgentHeadless": true, "clientHintsHeadless": false, "requestMetadataSource": "request_extra_info"},
		}},
		{"feed_document_not_ready", "", feedResult("document_not_ready", false, 0)},
		{"feed_verified_empty", "", feedResult("verified_empty", true, 0)},
		{"feed_candidates_rejected", "", feedResult("candidates_rejected", true, 2)},
		{"feed_zero_without_marker", "", feedResult("unverified", true, 0)},
		{"feed_missing_readiness", "", feedResult("unverified", nil, 0)},
		{"feed_wrong_document", "", map[string]any{"xFeedResult": map[string]any{"outcome": "unverified"}}},
		{"feed_unmatched_navigation", "", feedResult("unverified", true, 0)},
		{"feed_stale_empty_marker", "", map[string]any{"xFeedResult": map[string]any{"outcome": "unverified"}}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			e, state := singleSourceEngine(t, nil)
			manager := attachTestCapture(t, e)
			e.SetHeadlessFailureEnricher(headless.EnrichCaptureFailure)
			e.AttachCollectionCoordinator(collection.NewCoordinator(manager, nil, func() error { return nil }))
			settings, err := e.Settings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			settings.CollectionMode = "headless"
			if _, err := e.SaveSettings(ctx, settings); err != nil {
				t.Fatal(err)
			}
			e.ResetCaptureHeartbeat()
			if err := manager.Replace(ctx, func(context.Context, uint64) (captureruntime.Process, error) {
				return &headlessTestProcess{&runtimeTestProcess{done: make(chan error, 1)}}, nil
			}); err != nil {
				t.Fatal(err)
			}
			session, err := e.StartVisibleUpdate(ctx, "offline navigation fixture")
			if err != nil {
				t.Fatal(err)
			}
			run := session.Runs[0]
			command, err := e.claimCommandForCollector(ctx, run.ID, "fixture", "headless", collection.BackendHeadless)
			if err != nil || command == nil {
				t.Fatalf("claim: %+v %v", command, err)
			}
			if scenario.category == "" {
				command.Payload["sourceHydrationTimeoutMs"] = 1000
				command.Payload["scrolls"] = 0
			}
			_, err = process.Capture(ctx, run.Source, command.Payload)
			if err == nil {
				t.Fatal("expected a capture failure")
			}
			if _, err := e.FailCommand(ctx, command.ID, run.ID, e.classifyCaptureFailure(err, collection.BackendHeadless, run.Source, run.ID)); err != nil {
				t.Fatal(err)
			}
			stored, err := state.GetRun(ctx, run.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := scenario.details
			code := "headless_navigation_failed"
			message := "navigation_failed: Chrome could not navigate to the requested source page"
			retryable := true
			if scenario.category != "" {
				want["cdpCommand"] = "Page.navigate"
				want["chromeErrorCategory"] = scenario.category
			} else {
				code = "headless_empty_unverified"
				message = "empty_unverified: no source post evidence was captured"
			}
			switch scenario.name {
			case "forbidden_response":
				retryable = false
				message = "Headless navigation to the source was refused (HTTP 403)."
			case "feed_verified_empty":
				code = "headless_empty_verified"
				message = "The X Home feed explicitly reported that it had no posts."
			}
			if stored.BridgeCommandStatus != "failed" || stored.Error == nil || stored.Error.Code != code ||
				stored.Error.Stage != "capture" || stored.Error.Retryable != retryable || stored.Error.Message != message ||
				!reflect.DeepEqual(stored.Error.Details, want) {
				t.Fatalf("unexpected persisted capture failure: command=%s error=%+v", stored.BridgeCommandStatus, stored.Error)
			}
		})
	}
	if err := process.CloseForRetry(ctx); err != nil {
		t.Fatal(err)
	}
}
