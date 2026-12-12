package engine

import (
	"errors"

	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Injected development collectors require current or retained Bridge authorization.
// Ordinary Browser dispatch never uses these grants to bypass Bridge readiness.
func (e *Engine) bindInjectedReadiness(runtime *collection.Coordinator) {
	runtime.SetInjectedReadiness(func() error {
		if len(headlessGrantedSources(e.BridgeStatus())) > 0 {
			return nil
		}
		e.mu.RLock()
		retained := len(e.headlessAccess) > 0
		e.mu.RUnlock()
		if retained && e.captureOwner != nil && (e.captureOwner.Snapshot().Driver == "headless" || runtime.Status().NativeReaderOnly) {
			return nil
		}
		return errors.New("waiting for browser source-access confirmation before headless handoff")
	})
}

func (e *Engine) injectedCaptureActive() bool {
	return e.collectionRuntime != nil && e.collectionRuntime.InjectedCaptureActive()
}

func headlessGrantedSources(status BridgeStatus) []domain.Source {
	if !status.Compatible || status.Actual == nil {
		return nil
	}
	var sources []domain.Source
	for _, source := range status.Actual.SourceAccess.Sources {
		if source.Ready && source.PermissionGranted && source.ScriptRegistered && collection.HeadlessSourceSupported(domain.Source(source.Source)) {
			sources = append(sources, domain.Source(source.Source))
		}
	}
	return sources
}

func (e *Engine) headlessSourceAuthorized(source domain.Source) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, allowed := range e.headlessAccess {
		if allowed == source {
			return true
		}
	}
	return false
}
