package collection

// WorkerRoute identifies the internal consumer of already-pinned commands.
// Bridge and independent Daily owners are dispatched separately.
type WorkerRoute struct {
	Driver     string
	Collector  string
	WorkerID   string
	Generation uint64
}

func (c *Coordinator) WorkerRoute() (WorkerRoute, bool) {
	s := c.Status()
	if s.NativeReaderOnly {
		return WorkerRoute{}, false
	}
	switch {
	case s.Effective == "browser":
		// Availability controls new work. Existing Quiet commands must still be
		// processed by Quiet if its availability changed after admission.
		return WorkerRoute{Driver: s.Effective, Collector: BackendQuiet, WorkerID: "aku-browser-quiet-v1", Generation: s.Generation}, true
	case c.injected != nil && s.Effective == BackendHeadless:
		return WorkerRoute{Driver: s.Effective, Collector: BackendHeadless, WorkerID: "aku-headless-v1", Generation: s.Generation}, true
	default:
		return WorkerRoute{}, false
	}
}

func (c *Coordinator) InjectedCaptureActive() bool {
	return c.injected != nil && c.Status().Effective == BackendHeadless
}
