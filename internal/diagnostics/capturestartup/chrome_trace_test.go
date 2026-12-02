package capturestartup

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testHost = "http://127.0.0.1:11122/split-capture-host#private-test-fragment"
	testID   = "abcdefghijklmnopabcdefghijklmnop"
)

func chromeSample(t *testing.T, id string, alter func([]chromeEvent) []chromeEvent) []byte {
	t.Helper()
	var events []chromeEvent
	add := func(name, phase string, ts, duration float64) *chromeEvent {
		events = append(events, chromeEvent{Name: name, Ph: phase, Ts: ts, Dur: duration, Pid: 4, Tid: 8})
		return &events[len(events)-1]
	}
	start := add("NavigationStartToNavigationCommitSent", "b", 10, 0)
	start.Args.PageLoad.URL, start.Args.PageLoad.ID = testHost, 1
	end := add("NavigationCommitSentToParseStart", "b", 80, 0)
	end.Args.PageLoad.URL, end.Args.PageLoad.ID = testHost, 1
	host := add("RenderFrameHostImpl::CommitNavigation", "X", 70, 2)
	host.Args.URL, host.Args.Request.ID = testHost, 1
	host.Args.Request.FrameTree.Current.Type, host.Args.Request.Host.Process.ID = "PRIMARY_MAIN_FRAME", 21
	add("NavigationRequest::CommitNavigation", "X", 50, 26)
	add("ScriptInjectionTracker::ReadyToCommitNavigation", "X", 54, 9).Args.Process.ID = 21
	check := add("ScriptInjectionTracker/DoStaticContentScriptMatch", "X", 55, 1)
	check.Args.Process.ID, check.Args.Extension.ID = 21, id
	if alter != nil {
		events = alter(events)
	}
	raw, err := json.Marshal(map[string]any{"traceEvents": events})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestStaticCheckBindsFirstMainFrameCommit(t *testing.T) {
	other := strings.Repeat("p", 32)
	tests := []struct {
		name, id, want string
		alter          func([]chromeEvent) []chromeEvent
	}{
		{"observed", testID, "observed", nil},
		{"other extensions", other, "not_observed_in_scope", nil},
		{"missing extension ID", "", "unverified", nil},
		{"missing checks", testID, "unverified", func(e []chromeEvent) []chromeEvent { return e[:5] }},
		{"another renderer", testID, "unverified", func(e []chromeEvent) []chromeEvent { e[5].Args.Process.ID++; return e }},
		{"ambiguous scope", testID, "unverified", func(e []chromeEvent) []chromeEvent { return append(e, e[4]) }},
		{"other navigation", testID, "unverified", func(e []chromeEvent) []chromeEvent { e[2].Args.Request.ID++; return e }},
		{"subframe", testID, "unverified", func(e []chromeEvent) []chromeEvent { e[2].Args.Request.FrameTree.Current.Type = "SUBFRAME"; return e }},
		{"later check ignored", other, "not_observed_in_scope", func(e []chromeEvent) []chromeEvent {
			later := e[5]
			later.Ts, later.Args.Extension.ID = 91, testID
			return append(e, later)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyChromeTrace(chromeSample(t, tc.id, tc.alter), testHost, testID); got.state != tc.want {
				t.Fatalf("got %+v, want %s", got, tc.want)
			}
		})
	}
}

func TestChromeObservationIsOneShotAndPrivate(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "sidecar.exe")
	origins := []string{"chrome-extension://" + testID}
	var b bytes.Buffer
	trace := New(log.New(&b, "", 0))
	prepare := func() *ChromeObservation { return trace.PrepareChromeObservation(exe, dir, testHost, origins) }
	if prepare() != nil {
		t.Fatal("default enabled")
	}
	if err := os.WriteFile(filepath.Join(dir, requestFile), nil, 0600); err != nil {
		t.Fatal(err)
	}
	obs := prepare()
	if obs == nil || len(obs.Flags()) == 0 || prepare() != nil {
		t.Fatal("one-shot admission failed")
	}
	trace.HostServed()
	if err := os.WriteFile(obs.file, chromeSample(t, testID, nil), 0600); err != nil {
		t.Fatal(err)
	}
	obs.Observe(context.Background())
	if _, err := os.Stat(filepath.Dir(obs.file)); !os.IsNotExist(err) {
		t.Fatal("raw trace retained")
	}
	if !strings.Contains(b.String(), "doc=1 static_check=observed") || strings.Contains(b.String(), testID) || strings.Contains(b.String(), "private-test-fragment") {
		t.Fatal(b.String())
	}
}

func TestStaticCheckFencesReplacementAndMultipleDocuments(t *testing.T) {
	var b bytes.Buffer
	trace := New(log.New(&b, "", 0))
	trace.HostServed()
	trace.HostServed()
	trace.staticCheck(checkResult{"observed", "none"})
	if !strings.Contains(b.String(), "static_check=unverified reason=first_document_not_unique") {
		t.Fatal(b.String())
	}
	trace = New(log.New(&b, "", 0))
	trace.Retire()
	trace.staticCheck(unverified("trace_unavailable"))
	if strings.Count(b.String(), "static_check=") != 1 {
		t.Fatal(b.String())
	}
}
