package collection

import (
	"context"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type captureProcessStub struct {
	*testProcess
	source  domain.Source
	payload map[string]any
	calls   int
}

func (p *captureProcessStub) Capture(_ context.Context, source domain.Source, payload map[string]any) (domain.Observation, error) {
	p.calls++
	p.source, p.payload = source, payload
	return domain.Observation{Source: source, Coverage: map[string]any{"collector": "replacement"}}, nil
}

func TestCoordinatorCapturesOnlyWithCurrentHeadlessBackend(t *testing.T) {
	ctx := context.Background()
	owner, err := captureruntime.New(proc("browser"))
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Terminate()
	backend := &captureProcessStub{testProcess: proc(BackendHeadless)}
	c := NewCoordinator(owner, func(_ context.Context, mode string, _ uint64) (captureruntime.Process, error) {
		if mode != BackendHeadless {
			t.Fatalf("unexpected launch mode %q", mode)
		}
		return backend, nil
	}, func() error { return nil })
	c.Request(BackendHeadless)
	c.reconcile(ctx)

	result, err := c.Capture(ctx, domain.SourceLinkedIn, map[string]any{"scrolls": 2})
	if err != nil {
		t.Fatal(err)
	}
	if backend.calls != 1 || backend.source != domain.SourceLinkedIn || backend.payload["scrolls"] != 2 ||
		result.Source != domain.SourceLinkedIn || result.Coverage["collector"] != "replacement" {
		t.Fatalf("capture did not round-trip through the replacement backend: calls=%d source=%s payload=%v result=%+v", backend.calls, backend.source, backend.payload, result)
	}

	// A replacement made directly by the runtime has no collector bound through the coordinator.
	if err := owner.Replace(ctx, func(context.Context, uint64) (captureruntime.Process, error) {
		return proc(BackendHeadless), nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Capture(ctx, domain.SourceLinkedIn, nil); err == nil || backend.calls != 1 {
		t.Fatalf("stale backend accepted capture: calls=%d err=%v", backend.calls, err)
	}
}
