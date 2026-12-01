package headless

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"strings"
	"testing"
	"time"
)

const validWorkerLine = `{"operation":"headless_worker","phase":"request_failed","level":"error","sequence":1,"reason":"invalid_json","ignored":"private"}`

func TestWorkerDiagnosticFramingAndFiltering(t *testing.T) {
	events := make(chan workerEvent, 2)
	stream := &workerLines{events: events}
	for _, invalid := range []string{
		"private text", "{", strings.Replace(validWorkerLine, "headless_worker", "elsewhere", 1),
		strings.Replace(validWorkerLine, "request_failed", "private phase", 1), strings.Replace(validWorkerLine, "invalid_json", "private reason", 1),
		strings.Replace(validWorkerLine, "error", "info", 1), strings.Replace(validWorkerLine, ":1,", ":0,", 1),
		strings.Replace(validWorkerLine, ":1,", ":9007199254740992,", 1),
	} {
		io.WriteString(stream, invalid+"\n")
	}
	io.WriteString(stream, strings.Repeat("z", maxDiagnosticLine+1))
	io.WriteString(stream, validWorkerLine+"\n"+validWorkerLine[:20])
	if len(events) != 0 {
		t.Fatal("forwarded invalid, oversized or partial line")
	}
	io.WriteString(stream, validWorkerLine[20:]+"\r\n")
	if len(events) != 1 {
		t.Fatal("expected exactly one reassembled diagnostic")
	}
	e := <-events
	if e.Reason != "invalid_json" || e.Sequence != 1 {
		t.Fatalf("unexpected event: %+v", e)
	}
	io.WriteString(stream, strings.Repeat(validWorkerLine+"\n", 200))
	if len(events) != cap(events) {
		t.Fatal("bounded queue should be full")
	}
	io.WriteString(stream, validWorkerLine)
	if len(stream.line) > maxDiagnosticLine {
		t.Fatal("unbounded partial line")
	}
}

func TestIdleReleaseDiagnosticOnlyAcceptsOwnedBrowserLifecycle(t *testing.T) {
	const lifecycleID = "11223344-5566-4788-99aa-bbccddeeff00"
	verified := "{\"operation\":\"headless_worker\",\"phase\":\"idle_close\",\"level\":\"info\",\"sequence\":1,\"browser_lifecycle_id\":\"" + lifecycleID + "\",\"ignored\":\"private\"}"
	failed := "{\"operation\":\"headless_worker\",\"phase\":\"idle_close\",\"level\":\"error\",\"sequence\":2,\"browser_lifecycle_id\":\"" + lifecycleID + "\",\"reason\":\"owned_chrome_cleanup_failed\"}"
	buffer := make(chan workerEvent, 2)
	owned := &workerLines{events: buffer, ownedBrowser: true}
	quiet := &workerLines{events: buffer}
	io.WriteString(quiet, verified+"\n"+failed+"\n")
	for _, invalid := range []string{
		strings.Replace(verified, lifecycleID, "private-browser-identifier", 1),
		strings.Replace(verified, lifecycleID, "", 1),
		strings.Replace(verified, "idle_close", "request_failed", 1),
		strings.Replace(verified, "\"ignored\":\"private\"", "\"reason\":\"worker_error\"", 1),
	} {
		io.WriteString(owned, invalid+"\n")
	}
	if len(buffer) != 0 {
		t.Fatal("forwarded unverified or foreign-launcher idle diagnostic")
	}
	io.WriteString(owned, verified+"\n"+failed+"\n")
	if len(buffer) != 2 {
		t.Fatal("expected verified and failed idle diagnostics")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	events, done := make(chan workerEvent), make(chan struct{})
	var output bytes.Buffer
	go func() {
		defer close(done)
		forwardWorkerEvents(ctx, log.New(&output, "", 0), "headless", events)
	}()
	for i := 0; i < 2; i++ {
		entry := <-buffer
		select {
		case events <- entry:
		case <-ctx.Done():
			t.Fatal("worker diagnostic drain stalled")
		}
	}
	cancel()
	<-done
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 || strings.Contains(output.String(), "private") {
		t.Fatalf("unexpected log projection: %s", output.String())
	}
	for i, want := range []struct{ outcome, reason string }{{"verified", ""}, {"failed", "owned_chrome_cleanup_failed"}} {
		var event struct {
			Outcome string `json:"outcome"`
			Detail  struct {
				BrowserLifecycleID string `json:"browser_lifecycle_id"`
				Reason             string `json:"reason"`
			} `json:"detail"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(lines[i], "sidecar_activity ")), &event); err != nil || event.Outcome != want.outcome || event.Detail.BrowserLifecycleID != lifecycleID || event.Detail.Reason != want.reason {
			t.Fatalf("unexpected idle release log %d: %s (%v)", i, lines[i], err)
		}
	}
}

func TestWorkerDiagnosticsCapsOutputPerWindow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	events := make(chan workerEvent)
	done := make(chan struct{})
	var output bytes.Buffer
	go func() {
		defer close(done)
		forwardWorkerEvents(ctx, log.New(&output, "", 0), "quiet", events)
	}()
	for i := 0; i < 200; i++ {
		select {
		case events <- workerEvent{Phase: "request_failed", Reason: "invalid_json", Sequence: uint64(i + 1)}:
		case <-ctx.Done():
			t.Fatal("worker diagnostic drain stalled")
		}
	}
	cancel()
	<-done
	if got := bytes.Count(output.Bytes(), []byte("\n")); got != workerEventLimit {
		t.Fatalf("logged %d records; want %d", got, workerEventLimit)
	}
}
