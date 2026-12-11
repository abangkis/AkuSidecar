package headless

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type lifecycleTestPipe struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func (p *lifecycleTestPipe) Write(frame []byte) (int, error) {
	if p.cancel != nil {
		p.cancel()
	}
	return p.Buffer.Write(frame)
}

func (*lifecycleTestPipe) Close() error { return nil }

func TestCaptureLifecycleIgnoresMissingStaleAndLateEvidence(t *testing.T) {
	const current = "11223344-5566-4788-99aa-bbccddeeff00"
	const previous = "00112233-4455-4677-88aa-bbccddeeff00"
	for _, scenario := range []struct {
		name string
		raw  json.RawMessage
		late bool
		want string
	}{
		{name: "missing"},
		{name: "invalid", raw: json.RawMessage(`[]`)},
		{name: "reuses retired ID", raw: json.RawMessage(`{"state":"cold_resume","id":"` + current + `","previousId":"` + current + `"}`)},
		{name: "warm carries a stale predecessor", raw: json.RawMessage(`{"state":"warm_reuse","id":"` + current + `","previousId":"` + previous + `"}`)},
		{name: "attributed", raw: json.RawMessage(`{"state":"cold_resume","id":"` + current + `","previousId":"` + previous + `"}`), want: "cold_resume"},
		{name: "canceled after dispatch", raw: json.RawMessage(`{"state":"cold_resume","id":"` + current + `","previousId":"` + previous + `"}`), late: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			input := &lifecycleTestPipe{}
			if scenario.late {
				input.cancel = cancel
			}
			p := &Process{input: input, replies: make(chan reply, 1)}
			p.replies <- reply{ID: 1, OK: true, Result: json.RawMessage(`{"source":"x"}`), BrowserLifecycle: scenario.raw}
			evidence := workerprotocol.BrowserLifecycle{State: "warm_reuse", ID: previous}
			observation, err := p.Capture(workerprotocol.ObserveBrowserLifecycle(ctx, &evidence), domain.SourceX, nil)
			if err != nil || observation.Source != domain.SourceX {
				t.Fatalf("capture behavior changed: source=%q err=%v", observation.Source, err)
			}
			if evidence.State != scenario.want || (scenario.want == "" && (evidence.ID != "" || evidence.PreviousID != "")) {
				t.Fatalf("lifecycle evidence=%+v, want state %q", evidence, scenario.want)
			}
		})
	}
}
