package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/captureactivity"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/readerbroker"
)

func TestReaderBrokerCollectorCannotClaimUnattachedClick(t *testing.T) {
	s, token := splitTestServer(t)
	blocked := &pendingSplitAction{action: splitCaptureAction{ID: "split_reader", Type: "open_native_post"}, brokerReady: make(chan struct{}), brokerDone: make(chan error, 1)}
	background := &pendingSplitAction{action: splitCaptureAction{ID: "split_background", Type: "ping"}}
	s.splitCapture.actions = []*pendingSplitAction{blocked, background}
	w := splitRequest(s, token, s.splitCapture.key, "GET", "/api/bridge/split-capture/next", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "split_background") || blocked.claimed {
		t.Fatalf("unattached reader claimed: %d %s", w.Code, w.Body)
	}
}

func TestReaderBrokerForegroundReturnsManualRequiredAfterNavigationFallback(t *testing.T) {
	s, token := splitTestServer(t)
	s.SetSplitReaderBroker(func(context.Context, string) (readerbroker.Target, func(context.Context) error, error) {
		return readerbroker.Target{HWND: 1}, func(context.Context) error { return nil }, nil
	})
	entry := &pendingSplitAction{
		action:                         splitCaptureAction{ID: "split_reader", Type: "open_native_post"},
		claimed:                        true,
		directReader:                   true,
		completed:                      true,
		readerManualForegroundRequired: true,
		completionResult:               &splitActionResult{OK: true},
		brokerReady:                    make(chan struct{}),
		brokerDone:                     make(chan error, 1),
	}
	close(entry.brokerReady)
	entry.brokerDone <- nil
	s.splitCapture.actions = []*pendingSplitAction{entry}
	w := splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/foreground/split_reader", "{}")
	if w.Code != 200 {
		t.Fatalf("foreground fallback=%d %s", w.Code, w.Body)
	}
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["foreground"] != false || result["manualRequired"] != true || result["message"] != nativeReaderManualForegroundMessage {
		t.Fatalf("manual foreground result was not explicit: %+v", result)
	}
	if w := splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/foreground/split_reader", "{}"); w.Code != 409 {
		t.Fatal("manual foreground response was replayed", w.Code, w.Body)
	}
}

func TestReaderBrokerMatchesClickAndVerifiesHelperBeforeCaptureSuccess(t *testing.T) {
	t.Run("ordinary", func(t *testing.T) { testReaderBrokerSuccess(t, false, true, false) })
	t.Run("observation", func(t *testing.T) { testReaderBrokerSuccess(t, true, true, false) })
	t.Run("first open", func(t *testing.T) { testReaderBrokerSuccess(t, false, true, true) })
	t.Run("deferred selection", func(t *testing.T) { testReaderBrokerSuccess(t, true, true, true) })
	t.Run("legacy UI", func(t *testing.T) { testReaderBrokerSuccess(t, true, false, false) })
}

func testReaderBrokerSuccess(t *testing.T, requestReuse, progress, deferred bool) {
	reuse := requestReuse && progress
	s, token := splitTestServer(t)
	req := readerbroker.Request{RequestID: "broker_" + strings.Repeat("a", 32), Source: "x", URL: "https://x.com/a/status/1"}
	verified := 0
	s.SetSplitReaderBroker(func(context.Context, string) (readerbroker.Target, func(context.Context) error, error) {
		return readerbroker.Target{HWND: 123, PID: 456, Value: 1, Action: "split_reader", Expires: time.Now().Add(time.Second)}, func(context.Context) error { verified++; return nil }, nil
	})
	entry := &pendingSplitAction{action: splitCaptureAction{ID: "split_reader", Type: "open_native_post", RequestID: req.RequestID, Source: req.Source, URL: req.URL}, brokerReady: make(chan struct{}), brokerDone: make(chan error, 1)}
	if progress {
		entry.foregroundReady = make(chan struct{})
	}
	manager, err := captureruntime.New(&splitLeaseProcess{done: make(chan error, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(manager.Terminate)
	entry.runtimeLease, err = manager.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	releases := 0
	entry.interactionRelease = func() { releases++ }
	entry.result = make(chan splitActionResult, 1)
	s.splitCapture.actions = []*pendingSplitAction{entry}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- s.HandleReaderBroker(ctx, req, func(target readerbroker.Target) (readerbroker.Reply, error) {
			if target.HWND != 123 {
				t.Error("wrong target")
			}
			return readerbroker.Reply{OK: true, Readback: true}, nil
		})
	}()
	w := splitRequest(s, token, s.splitCapture.key, "GET", "/api/bridge/split-capture/next", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	w = splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/prepare/split_reader", "{}")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if manager.Snapshot().ActiveLeases != 1 || releases != 0 {
		t.Fatal("profile released before foreground")
	}
	body := "{}"
	if deferred {
		body = `{"selectAfterForeground":true}`
		if !reuse {
			body = `{"selectAfterForeground":true,"firstOpen":true}`
		}
		if early := splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/selected/split_reader", "{}"); early.Code != 409 {
			t.Fatal("early selection acknowledged")
		}
	} else if requestReuse {
		body = `{"observeReuse":true}`
	}
	w = splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/foreground/split_reader", body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if verified != 1 || !entry.readerForegroundVerified {
		t.Fatal("server verification missing")
	}
	if deferred {
		if !strings.Contains(w.Body.String(), `"selectionPending":true`) || manager.Snapshot().ActiveLeases != 1 || releases != 0 {
			t.Fatal("profile released before selection", w.Body)
		}
		select {
		case <-entry.foregroundReady:
			t.Fatal("UI released before selection")
		default:
		}
		w = splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/selected/split_reader", "{}")
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		if !reuse && !strings.Contains(w.Body.String(), `"observeFirst":true`) {
			t.Fatal("missing first-open acknowledgement", w.Body)
		}
		if replay := splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/reader/selected/split_reader", "{}"); replay.Code != 409 {
			t.Fatal("selection replay accepted")
		}
	}
	if strings.Contains(w.Body.String(), `"observeReuse":true`) != reuse || entry.readerObservationOnly != reuse {
		t.Fatal(w.Body)
	}
	if reuse {
		if manager.Snapshot().ActiveLeases != 0 || releases != 1 {
			t.Fatal("profile retained during read-only observation")
		}
		next, err := manager.Acquire()
		if err != nil {
			t.Fatal(err)
		}
		defer next.Release()
		w = splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/results/split_reader", `{"ok":true,"result":{"readerContent":{"state":"ready","readerMode":"reuse","reason":"ready","waitMs":4300,"retry":"none","timing":{"firstVisibleMs":1200,"firstReadyMs":4200,"stop":"ready"}}}}`)
		if w.Code != 204 || manager.Snapshot().ActiveLeases != 1 || releases != 1 {
			t.Fatal("late result disturbed new lease", w.Code, w.Body)
		}
		rows, err := s.engine.ReadSplitActionAudit(ctx, "", 24)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, row := range rows {
			if row.Reader != nil && row.Reader.FirstVisibleMS == 1200 && row.Reader.FirstReadyMS == 4200 && row.Reader.TimingStop == "ready" {
				found = true
			}
		}
		if !found {
			t.Fatal("missing persisted timing")
		}
	} else if manager.Snapshot().ActiveLeases != 1 || releases != 0 {
		t.Fatal("ordinary action must keep lease until result")
	}
	if !progress {
		return
	}
	select {
	case <-entry.foregroundReady:
	default:
		t.Fatal("no progress after verification")
	}
}

func TestSplitReaderObservationDoesNotBlockRotation(t *testing.T) {
	s, _ := splitTestServer(t)
	e := &pendingSplitAction{readerObservationOnly: true, claimed: true, action: splitCaptureAction{Type: "open_native_post", ID: "split_observe"}, result: make(chan splitActionResult, 1)}
	s.splitCapture.actions = []*pendingSplitAction{e}
	if err := s.RotateSplitCapture(); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-e.result:
		if !result.OK || !strings.Contains(string(result.Result), "owner_changed") {
			t.Fatal(result)
		}
	default:
		t.Fatal("rotation left UI waiting")
	}
}

type progressRecorder struct {
	*httptest.ResponseRecorder
	flushed chan struct{}
}

func (w *progressRecorder) Flush() { w.ResponseRecorder.Flush(); close(w.flushed) }

func TestSplitReaderSecondClickBeforeFirstBody(t *testing.T) {
	s := &Server{nativeReaderGate: make(chan struct{}, 1)}
	entry := &pendingSplitAction{foregroundReady: make(chan struct{}), result: make(chan splitActionResult, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		release, err := s.beginNativeReaderAction(r.Context())
		if err != nil {
			t.Error(err)
			return
		}
		unlock := sync.OnceFunc(release)
		defer unlock()
		close(entry.foregroundReady)
		if err := waitSplitResult(w, r, entry, nil, time.After(2*time.Second), unlock, func(captureactivity.WaitOutcome) {}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	req, err := http.NewRequestWithContext(ctx, "POST", server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.Header.Get("X-Aku-Reader-Progress") != "foreground" {
		t.Fatal("missing progress")
	}
	release, err := s.beginNativeReaderAction(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	entry.result <- splitActionResult{OK: true}
	var result splitActionResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil || !result.OK {
		t.Fatalf("bad final response %+v %v", result, err)
	}
	if len(s.nativeReaderGate) != 1 {
		t.Fatal("old result released next click")
	}
}

func TestSplitReaderProgressBeforeTerminal(t *testing.T) {
	for _, outcome := range []string{"success", "timeout", "stopped"} {
		t.Run(outcome, func(t *testing.T) {
			entry := &pendingSplitAction{foregroundReady: make(chan struct{}), result: make(chan splitActionResult, 1)}
			w := &progressRecorder{httptest.NewRecorder(), make(chan struct{})}
			stopped := make(chan struct{})
			timeout := make(chan time.Time, 1)
			done := make(chan error, 1)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			released := 0
			go func() {
				done <- waitSplitResult(&diagnosticResponseWriter{ResponseWriter: w}, httptest.NewRequestWithContext(ctx, "POST", "/", nil), entry, stopped, timeout, func() { released++ }, func(captureactivity.WaitOutcome) {})
			}()
			close(entry.foregroundReady)
			select {
			case <-w.flushed:
			case <-ctx.Done():
				t.Fatal("progress blocked on content")
			}
			if released != 1 || w.Header().Get("X-Aku-Reader-Progress") != "foreground" || strings.TrimSpace(w.Body.String()) != "" {
				t.Fatal("invalid progress")
			}
			switch outcome {
			case "success":
				entry.result <- splitActionResult{OK: true, Result: json.RawMessage(`{"ready":true}`)}
			case "timeout":
				timeout <- time.Now()
			case "stopped":
				close(stopped)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			var reply splitActionResult
			if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || reply.OK != (outcome == "success") || (!reply.OK && reply.Error == "") || released != 1 {
				t.Fatalf("bad terminal %s", w.Body)
			}
		})
	}
}

func TestReaderBrokerRejectsUncorrelatedRequest(t *testing.T) {
	s, _ := splitTestServer(t)
	var output strings.Builder
	s.logger = log.New(&output, "", 0)
	req := readerbroker.Request{RequestID: "broker_" + strings.Repeat("b", 32), Source: "x", URL: "https://x.com/a/status/1"}
	s.splitCapture.actions = []*pendingSplitAction{{action: splitCaptureAction{Type: "dispatch", RequestID: req.RequestID, Source: req.Source, URL: req.URL}, brokerReady: make(chan struct{}), brokerDone: make(chan error, 1)}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	called := false
	err := s.HandleReaderBroker(ctx, req, func(readerbroker.Target) (readerbroker.Reply, error) { called = true; return readerbroker.Reply{}, nil })
	if err == nil || called || s.splitCapture.actions[0].brokerAttached {
		t.Fatal("background action acquired native activation")
	}
	events := readActivityLines(t, output.String())
	if !errors.Is(err, context.DeadlineExceeded) || len(events) != 2 || events[0].Action != "" || events[1].Action != "" ||
		events[1].RequestID != req.RequestID || events[1].Outcome != "timed_out" || events[1].QueueWait != nil {
		t.Fatal(events)
	}
}

func TestReaderBrokerActivityConcurrentReceiptsBeforeQueue(t *testing.T) {
	s, _ := splitTestServer(t)
	var output strings.Builder
	s.logger = log.New(&output, "", 0)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	requests := []readerbroker.Request{
		{RequestID: domain.NewID("broker"), Source: "x", URL: "https://x.com/account/status/101"},
		{RequestID: domain.NewID("broker"), Source: "x", URL: "https://x.com/account/status/102"},
	}
	entries := make([]*pendingSplitAction, len(requests))
	verifyFailure := errors.New("PRIVATE_VERIFY")
	wantErrors := []error{nil, verifyFailure}
	done := make([]chan error, len(requests))
	for i, req := range requests {
		id := domain.NewID("split")
		entry := &pendingSplitAction{action: splitCaptureAction{Type: "open_native_post", ID: id, RequestID: req.RequestID, Source: req.Source, URL: req.URL},
			brokerReady: make(chan struct{}), brokerDone: make(chan error, 1), readerForeground: func(context.Context) error { return wantErrors[i] },
			brokerTarget: readerbroker.Target{HWND: uint64(i + 1), Action: id, Expires: time.Now().Add(3 * time.Second)}}
		close(entry.brokerReady)
		entries[i] = entry
		done[i] = make(chan error, 1)
		go func() {
			done[i] <- s.HandleReaderBroker(ctx, req, func(target readerbroker.Target) (readerbroker.Reply, error) {
				if target.Action != id {
					return readerbroker.Reply{}, errors.New("wrong action attached")
				}
				return readerbroker.Reply{OK: true, Applied: true, Readback: true, Ticket: "PRIVATE_TICKET"}, nil
			})
		}()
	}
	transport := s.splitCapture
	waitForSplitTest(t, "two broker receipts", func() bool {
		transport.mu.Lock()
		defer transport.mu.Unlock()
		return len(transport.readerBrokers) == 2
	})
	mismatch := requests[0]
	mismatch.URL = requests[1].URL
	if err := s.HandleReaderBroker(ctx, mismatch, nil); err == nil {
		t.Fatal("conflicting registration accepted")
	}
	transport.mu.Lock()
	for i := len(entries) - 1; i >= 0; i-- {
		entries[i].queuedAt = time.Now()
		transport.actions = append(transport.actions, entries[i])
	}
	transport.mu.Unlock()
	for i, result := range done {
		if err := <-result; err != wantErrors[i] {
			t.Fatal(err)
		}
	}

	events := readActivityLines(t, output.String())
	conflicts := 0
	for _, event := range events {
		if event.Operation == "reader_broker_admission" {
			conflicts++
			if event.RequestID != mismatch.RequestID || event.Action != "" || event.Phase != "not_admitted" || event.Outcome != "rejected" {
				t.Fatal(event)
			}
		}
	}
	if conflicts != 1 {
		t.Fatal("registration conflict count", conflicts)
	}
	rows, err := s.engine.ReadSplitActionAudit(ctx, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for i, req := range requests {
		id := entries[i].action.ID
		wantOutcome := "accepted"
		if wantErrors[i] != nil {
			wantOutcome = "rejected"
		}
		var phases []string
		for _, e := range events {
			if e.RequestID != req.RequestID || e.Operation != "reader_broker" {
				continue
			}
			phases = append(phases, e.Phase)
			if e.Sequence != len(phases) || e.Producer != "sidecar" || e.Elapsed == nil {
				t.Fatal(e)
			}
			if e.Phase == "received" {
				if e.Action != "" || e.QueueWait != nil {
					t.Fatal(e)
				}
			} else if e.Action != id {
				t.Fatal("wrong join", e)
			}
			if (e.Phase == "attached" || e.Phase == "terminal") && (e.QueueWait == nil || *e.QueueWait < 0) {
				t.Fatal(e)
			}
			if e.Phase == "activation" && (e.Verified == nil || *e.Verified != (wantErrors[i] == nil)) {
				t.Fatal(e)
			}
			if e.Phase == "terminal" && e.Outcome != wantOutcome {
				t.Fatal(e)
			}
		}
		if strings.Join(phases, ",") != "received,attached,activation_started,helper_reply,activation,terminal" {
			t.Fatal(phases)
		}
		seen := map[string]int{}
		for _, row := range rows {
			if row.ActionID == id {
				seen[row.Phase+"/"+row.Outcome]++
			}
		}
		if len(seen) != 3 || seen["reader_broker_attached/accepted"] != 1 || seen["reader_foreground/pending"] != 1 || seen["reader_foreground/"+wantOutcome] != 1 {
			t.Fatal(seen)
		}
	}
	for _, private := range []string{"PRIVATE_TICKET", verifyFailure.Error(), requests[0].URL, requests[1].URL} {
		if strings.Contains(output.String(), private) {
			t.Fatal("private field in log")
		}
	}
}
