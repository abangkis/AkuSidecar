package collection

import (
	"context"
	"errors"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Only development runtimes and fixtures supply a second capture process.
// A standard Browser coordinator has no alternate launcher or readiness check.
type injectedCollector struct {
	validate   func() error
	readiness  func() error
	available  bool
	backend    CaptureBackend
	generation uint64
}

// NewCoordinator explicitly opts into the supplied development backend.
// Standard startup uses NewBrowserCoordinator.
func NewCoordinator(owner *captureruntime.Manager, launch func(context.Context, string, uint64) (captureruntime.Process, error), validate func() error) *Coordinator {
	c := NewBrowserCoordinator(owner, launch)
	if validate != nil {
		c.injected = &injectedCollector{validate: validate, available: validate() == nil}
	}
	return c
}

// Bound before Start. The Browser-only path never retains this callback.
func (c *Coordinator) SetInjectedReadiness(check func() error) {
	if c.injected != nil {
		c.injected.readiness = check
	}
}

func (i *injectedCollector) bind(mode string, generation uint64, process captureruntime.Process) {
	i.backend = nil
	if mode == BackendHeadless {
		i.backend, _ = process.(CaptureBackend)
		i.generation = generation
	}
}

func (c *Coordinator) validateInjectedSelection(mode string, sources []domain.Source) error {
	if c.owner.Persistent() && mode != "browser" {
		// X uses an independent daily collector; this validation must not
		// confuse it with replacement of the retained main browser.
		if mode != BackendHeadless || len(sources) == 0 {
			return captureruntime.ErrPersistent
		}
		for _, source := range sources {
			if source != domain.SourceX {
				return captureruntime.ErrPersistent
			}
		}
	}
	c.mu.Lock()
	development := c.developmentSession
	concurrent := c.concurrentSession != nil
	c.mu.Unlock()
	if concurrent {
		if mode != BackendHeadless || len(sources) != 1 || sources[0] != domain.SourceX {
			return errors.New("synthetic concurrency requires X headless collection")
		}
	}
	if development && mode != BackendHeadless {
		return errors.New("development session requires headless collection")
	}
	if mode != "browser" && mode != BackendHeadless {
		return errors.New("unsupported collection mode")
	}
	if mode == BackendHeadless {
		if err := c.injected.validate(); err != nil {
			return err
		}
		for _, source := range sources {
			if !HeadlessSourceSupported(source) {
				return errors.New("selected source has no headless collector")
			}
		}
	}
	return nil
}

func browserModeError(mode string) error {
	if mode == BackendHeadless {
		return ErrHeadlessUnavailable
	}
	return errors.New("unsupported collection mode")
}

// Check the injected backend before releasing a healthy authenticated owner.
func (c *Coordinator) prepareInjectedHandoff(parent context.Context, retiring bool) bool {
	if c.injected == nil {
		return false
	}
	if c.fixtureHooks != nil {
		if err := c.fixtureHooks.beforeHeadless(parent); err != nil {
			c.mu.Lock()
			c.failure = "synthetic session verification required"
			c.mu.Unlock()
			return false
		}
	}
	if err := c.injected.validate(); err != nil {
		c.mu.Lock()
		c.failure, c.retry = err.Error(), false
		c.mu.Unlock()
		return false
	}
	if c.injected.readiness != nil && !retiring {
		if err := c.injected.readiness(); err != nil {
			c.mu.Lock()
			c.failure = err.Error()
			c.mu.Unlock()
			return false
		}
	}
	return true
}
