package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/captureactivity"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/capturestartup"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/readerbroker"
	"github.com/abangkis/AkuSidecar/internal/store"
)

// This transport is instantiated only by the Windows app-shell feature gate.
// It is deliberately ephemeral: Sidecar epoch + random capture-instance key
// fence old workers, and at-most-once claims never replay an interactive action.
const splitActionLimit = 32
const splitActionTimeout = 115 * time.Second
const readerBrokerConversationLimit = 256

func (s *Server) CaptureStartupTrace() *capturestartup.Trace { return s.captureStartup }

// split-action audit records only the metadata needed to correlate explicit
// user actions with native foreground samples. Never pass action payloads,
// URLs, source content, bridge credentials, or error strings to this store.
func (s *Server) splitActionAuditRecord(action splitCaptureAction, phase, outcome string) (store.SplitActionAudit, bool) {
	if s.engine == nil || (action.Type != "open_source" && action.Type != "open_native_post") || !splitID(action.ID) {
		return store.SplitActionAudit{}, false
	}
	switch phase {
	case "queued", "claimed", "reader_broker_attached", "reader_prepare", "reader_foreground", "result":
	default:
		return store.SplitActionAudit{}, false
	}
	switch outcome {
	case "", "pending", "accepted", "rejected":
	default:
		return store.SplitActionAudit{}, false
	}
	return store.SplitActionAudit{
		ActionID: action.ID, ActionType: action.Type, Phase: phase, Outcome: outcome,
		OccurredAt: time.Now().UTC().Format(time.RFC3339Nano),
	}, true
}

func (s *Server) persistSplitActionAudit(ctx context.Context, value store.SplitActionAudit) {
	err := s.engine.RecordSplitActionAudit(ctx, value)
	if err != nil && s.logger != nil {
		operational.Problem(s.logger, "split_action", "persist_audit", "unavailable", err, "")
	}
}

func (s *Server) auditSplitAction(ctx context.Context, action splitCaptureAction, phase, outcome string) {
	if value, ok := s.splitActionAuditRecord(action, phase, outcome); ok {
		s.persistSplitActionAudit(ctx, value)
	}
}

//go:embed split_ui_bridge.js
var splitUIBridge []byte

type splitCaptureAction struct {
	TimelineID       string   `json:"timelineId,omitempty"`
	ActorURL         string   `json:"actorUrl,omitempty"`
	LookupIntent     string   `json:"lookupIntent,omitempty"`
	ID               string   `json:"id"`
	Type             string   `json:"type"`
	Source           string   `json:"source,omitempty"`
	URL              string   `json:"url,omitempty"`
	RunID            string   `json:"runId,omitempty"`
	LeaseID          string   `json:"leaseId,omitempty"`
	RecaptureID      string   `json:"recaptureId,omitempty"`
	ActionID         string   `json:"actionId,omitempty"`
	RequestID        string   `json:"requestId,omitempty"`
	CandidateIDs     []string `json:"candidateIds,omitempty"`
	HostOnly         bool     `json:"hostOnly,omitempty"`
	JournalOperation string   `json:"journalOperation,omitempty"`
	PreviewToken     string   `json:"previewToken,omitempty"`
}
type splitActionResult struct {
	OK      bool            `json:"ok"`
	Error   string          `json:"error,omitempty"`
	Message string          `json:"message,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}
type pendingSplitAction struct {
	foregroundReady                     chan struct{}
	readerCollection                    string
	collectionCleanupGeneration         uint64
	browserRecaptureGeneration          uint64
	action                              splitCaptureAction
	queuedAt                            time.Time
	activity                            *captureactivity.SplitAction
	claimed                             bool
	result                              chan splitActionResult
	readerPreparing                     bool
	readerPrepareCancel                 context.CancelFunc
	sourcePreparing                     bool
	sourcePrepared                      bool
	interactionRelease                  func()
	readerForeground                    func(context.Context) error
	readerNavigatePost                  func(context.Context) error
	readerForegroundVerified            bool
	readerReuseRequested                bool
	readerSelectionPending              bool
	readerFirstOpen                     bool
	readerObservationOnly               bool
	readerManualForegroundRequired      bool
	readerManualForegroundReplyConsumed bool
	brokerReady                         chan struct{}
	brokerDone                          chan error
	brokerAttached                      bool
	directReader                        bool
	brokerTarget                        readerbroker.Target
	runtimeLease                        *captureruntime.Lease
	detached                            bool
	completed                           bool
	completionResult                    *splitActionResult
}
type splitCaptureTransport struct {
	mu                      sync.Mutex
	key                     string
	closed                  bool
	actions                 []*pendingSplitAction
	readerBrokers           map[string]*readerBrokerConversation
	wake                    chan struct{}
	hostWake                chan struct{}
	hostWakeStreams         int
	hostRecoveryGranted     bool
	hostBootstrapped        bool
	done                    chan struct{}
	prepareReader           func(context.Context, string) (func(context.Context) error, error)
	prepareBrokerReader     func(context.Context, string) (readerbroker.Target, func(context.Context) error, error)
	prepareSourceWindow     func(context.Context, string) error
	directReader            func(context.Context, string, string, string) (readerbroker.NativePostPreparation, error)
	directReaderReadiness   func(context.Context) error
	runtime                 *captureruntime.Manager
	actionTimeout           time.Duration
	sourceTrackingSupported bool
	hostCloseSupported      bool
	hostOnlyRequired        bool
	hostOnlySupported       bool
	untrackedSourceOutcome  bool
}

type readerBrokerConversation struct {
	source    string
	url       string
	cancel    context.CancelFunc
	cancelled bool
	expires   time.Time
}

// Capability declarations cannot clear earlier unverified source outcomes.
// Only a fresh transport/owner boundary may clear that uncertainty.
func (s *Server) SplitCaptureReplacementReadiness(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t := s.splitCapture
	if t == nil {
		return errors.New("split capture transport unavailable")
	}
	t.mu.Lock()
	if t.directReaderReadiness != nil && !t.closed {
		check := t.directReaderReadiness
		t.mu.Unlock()
		return check(ctx)
	}
	defer t.mu.Unlock()
	if t.hostOnlyRequired && !t.hostOnlySupported {
		return errors.New("Bridge host-only retirement is not negotiated; update or reload AkuBridge before switching collection mode")
	}
	if t.closed || t.prepareSourceWindow == nil || !t.sourceTrackingSupported {
		return errors.New("Bridge source-window tracking is not negotiated")
	}
	if t.untrackedSourceOutcome {
		return errors.New("source window ownership is unverified")
	}
	return nil
}

// SetSplitCaptureRuntime adopts pending action ownership before exposing the
// manager to split admission. It does not rotate transport credentials or launch
// a browser; those belong to the eventual verified handoff coordinator.
func (s *Server) SetSplitCaptureRuntime(owner *captureruntime.Manager) error {
	t := s.splitCapture
	if t == nil {
		return errors.New("split capture transport unavailable")
	}
	if owner == nil {
		return errors.New("capture runtime unavailable")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.runtime != nil {
		return errors.New("split capture runtime already attached")
	}
	var adopted []*pendingSplitAction
	for _, entry := range t.actions {
		if entry == nil || entry.completed || entry.readerObservationOnly {
			continue
		}
		lease, err := owner.Acquire()
		if err != nil {
			for _, old := range adopted {
				old.runtimeLease.Release()
				old.runtimeLease = nil
			}
			return err
		}
		entry.runtimeLease = lease
		adopted = append(adopted, entry)
	}
	t.runtime = owner
	owner.SetExitObserver(s.retireReaderPassiveActions)
	return nil
}

func passiveCollectorProbe(action string) bool {
	return action == "ping" || action == "probe_source_sessions"
}

// Only read-only probes from the exited reader generation may be retired.
// User actions and collector work retain their existing completion guards.
func (s *Server) retireReaderPassiveActions(generation uint64) {
	t := s.splitCapture
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.directReader == nil {
		return
	}
	for _, entry := range append([]*pendingSplitAction(nil), t.actions...) {
		if entry.runtimeLease == nil || entry.runtimeLease.Generation() != generation || !passiveCollectorProbe(entry.action.Type) {
			continue
		}
		result := splitActionResult{Error: "browser_handoff_required", Message: "Browser probe skipped after native reader exit."}
		entry.completed, entry.completionResult = true, &result
		select {
		case entry.result <- result:
		default:
		}
		t.removeAction(entry)
	}
}

// Caller holds t.mu. A detached claimed action keeps both queue ownership and
// lease until its late result arrives; it cannot be claimed or replayed again.
func (t *splitCaptureTransport) removeAction(entry *pendingSplitAction) {
	for i, value := range t.actions {
		if value == entry {
			t.actions = append(t.actions[:i], t.actions[i+1:]...)
			break
		}
	}
	entry.releaseProfile()
}

// Called under t.mu. The result can still arrive after a verified read-only
// observation starts. Neither it nor cancellation may release a second lease.
func (entry *pendingSplitAction) releaseProfile() {
	if entry.runtimeLease != nil {
		entry.runtimeLease.Release()
		entry.runtimeLease = nil
	}
	if entry.interactionRelease != nil {
		entry.interactionRelease()
		entry.interactionRelease = nil
	}
}

func (s *Server) SetSplitReaderBroker(prepare func(context.Context, string) (readerbroker.Target, func(context.Context) error, error)) {
	if s.splitCapture == nil {
		return
	}
	s.splitCapture.mu.Lock()
	defer s.splitCapture.mu.Unlock()
	s.splitCapture.prepareBrokerReader = prepare
}

// Installed only for a headless native-reader process, never for a collector.
func (s *Server) SetSplitDirectNativeReader(prepare func(context.Context, string, string, string) (readerbroker.NativePostPreparation, error), readiness func(context.Context) error) {
	t := s.splitCapture
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.directReader, t.directReaderReadiness = prepare, readiness
}

// HandleReaderBroker is called only by the OS-authenticated native pipe server.
// The collector has no route to this entry point and never receives a ticket.
func (s *Server) HandleReaderBroker(ctx context.Context, req readerbroker.Request, activate func(readerbroker.Target) (readerbroker.Reply, error)) (retErr error) {
	if err := req.Validate(); err != nil {
		return err
	}
	t := s.splitCapture
	if t == nil {
		return errors.New("reader broker disabled")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	startedAt := time.Now()
	conversation := &readerBrokerConversation{source: req.Source, url: req.URL, cancel: cancel, expires: startedAt.Add(readerbroker.PreparationLifetime)}
	if err := t.registerReaderBroker(req, conversation, startedAt); err != nil {
		captureactivity.ReaderBrokerNotAdmitted(s.logger, req.RequestID, startedAt, err)
		return err
	}
	trace := captureactivity.BeginReaderBroker(s.logger, req.RequestID, startedAt)
	var stopped, manualForegroundRequired bool
	defer func() { trace.Finish(retErr, stopped, manualForegroundRequired) }()
	defer func() {
		t.mu.Lock()
		if t.readerBrokers[req.RequestID] == conversation {
			conversation.cancel = nil
			conversation.cancelled = true
			conversation.expires = time.Now().Add(readerbroker.PreparationLifetime)
		}
		t.mu.Unlock()
	}()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var entry *pendingSplitAction
	var attachedAt time.Time
	var attachedAudit store.SplitActionAudit
	var attachedAuditReady bool
	for entry == nil {
		t.mu.Lock()
		for _, a := range t.actions {
			if !a.completed && a.action.RequestID == req.RequestID && a.action.Type == "open_native_post" && a.action.Source == req.Source && a.action.URL == req.URL && a.brokerReady != nil && !a.brokerAttached {
				a.brokerAttached = true
				entry = a
				attachedAt = time.Now()
				attachedAudit, attachedAuditReady = s.splitActionAuditRecord(entry.action, "reader_broker_attached", "accepted")
				break
			}
		}
		closed := t.closed
		t.mu.Unlock()
		if entry != nil {
			trace.Attached(entry.action.ID, entry.queuedAt, attachedAt)
		}
		if attachedAuditReady {
			s.persistSplitActionAudit(ctx, attachedAudit)
			attachedAuditReady = false
		}
		if closed {
			if err := ctx.Err(); err != nil {
				return err
			}
			stopped = true
			return errors.New("reader broker stopped")
		}
		if entry != nil {
			t.notifyCapture()
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
	var outcome error
	defer func() {
		select {
		case entry.brokerDone <- outcome:
		default:
		}
	}()
	select {
	case <-ctx.Done():
		outcome = ctx.Err()
		return outcome
	case <-entry.brokerReady:
	}
	t.mu.Lock()
	target, verify := entry.brokerTarget, entry.readerForeground
	navigatePost := entry.readerNavigatePost
	directReader := entry.directReader
	entry.readerForeground = nil
	entry.readerNavigatePost = nil
	t.mu.Unlock()
	if target.HWND == 0 || verify == nil || !time.Now().Before(target.Expires) {
		outcome = errors.New("reader binding unavailable or expired")
		s.auditSplitAction(ctx, entry.action, "reader_foreground", "rejected")
		return outcome
	}
	s.auditSplitAction(ctx, entry.action, "reader_foreground", "pending")
	trace.Activating()
	activationStarted := time.Now()
	result, err := activate(target)
	returnedAt, contextEnded := time.Now(), ctx.Err() != nil
	trace.HelperReturned(activationStarted, returnedAt, target.Expires, contextEnded, result, err)
	foregroundVerified := false
	if err != nil {
		outcome = err
	} else if result.OK && result.Readback {
		outcome = verify(ctx)
		foregroundVerified = outcome == nil
	} else if directReader && readerbroker.CanNavigatePostWithoutForeground(result) {
		if ctx.Err() != nil {
			outcome = ctx.Err()
		} else if !time.Now().Before(target.Expires) {
			outcome = errors.New("reader binding unavailable or expired")
		} else if navigatePost == nil {
			outcome = errors.New("native reader navigation is unavailable")
		} else {
			outcome = navigatePost(ctx)
			manualForegroundRequired = outcome == nil
		}
	} else {
		outcome = errors.New("reader helper activation rejected")
	}
	if manualForegroundRequired {
		t.mu.Lock()
		entry.readerManualForegroundRequired = true
		t.mu.Unlock()
	}
	trace.Activation(foregroundVerified, err == nil && result.OK && result.Readback, manualForegroundRequired)
	if foregroundVerified {
		s.auditSplitAction(ctx, entry.action, "reader_foreground", "accepted")
	} else {
		s.auditSplitAction(ctx, entry.action, "reader_foreground", "rejected")
	}
	if foregroundVerified {
		t.mu.Lock()
		entry.readerForegroundVerified = true
		if entry.readerReuseRequested && !entry.directReader && !entry.completed && !t.closed {
			entry.releaseProfile()
			entry.readerObservationOnly = true
		}
		if entry.foregroundReady != nil && !entry.readerSelectionPending {
			close(entry.foregroundReady)
		}
		t.mu.Unlock()
	}
	return outcome
}

func (t *splitCaptureTransport) registerReaderBroker(req readerbroker.Request, conversation *readerBrokerConversation, now time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pruneReaderBrokersLocked(now)
	if old := t.readerBrokers[req.RequestID]; old != nil {
		if old.source != req.Source || old.url != req.URL {
			return errors.New("reader broker conversation mismatch")
		}
		if old.cancelled || old.cancel != nil {
			return context.Canceled
		}
	}
	if t.readerBrokers == nil {
		t.readerBrokers = make(map[string]*readerBrokerConversation)
	}
	if len(t.readerBrokers) >= readerBrokerConversationLimit {
		return errors.New("reader broker capacity reached")
	}
	t.readerBrokers[req.RequestID] = conversation
	return nil
}

// CancelReaderBroker retires only the exact UI click conversation. A bounded
// tombstone handles cancellation that arrives before Chrome launches the helper.
func (s *Server) CancelReaderBroker(req readerbroker.Request) error {
	if err := req.Validate(); err != nil {
		return err
	}
	t := s.splitCapture
	if t == nil {
		return errors.New("reader broker disabled")
	}
	now := time.Now()
	var wake bool
	var results []captureactivity.Event
	t.mu.Lock()
	t.pruneReaderBrokersLocked(now)
	if t.readerBrokers == nil {
		t.readerBrokers = make(map[string]*readerBrokerConversation)
	}
	conversation := t.readerBrokers[req.RequestID]
	if conversation != nil && (conversation.source != req.Source || conversation.url != req.URL) {
		t.mu.Unlock()
		return errors.New("reader broker conversation mismatch")
	}
	attached := false
	for _, entry := range t.actions {
		if entry != nil && !entry.completed && entry.action.Type == "open_native_post" &&
			entry.action.RequestID == req.RequestID && entry.action.Source == req.Source && entry.action.URL == req.URL &&
			entry.brokerReady != nil && entry.brokerAttached {
			attached = true
			break
		}
	}
	if attached {
		t.mu.Unlock()
		return nil
	}
	if conversation == nil {
		if len(t.readerBrokers) >= readerBrokerConversationLimit {
			t.mu.Unlock()
			return errors.New("reader broker capacity reached")
		}
		conversation = &readerBrokerConversation{source: req.Source, url: req.URL}
		t.readerBrokers[req.RequestID] = conversation
	}
	conversation.cancelled = true
	conversation.expires = now.Add(readerbroker.PreparationLifetime)
	if conversation.cancel != nil {
		conversation.cancel()
		conversation.cancel = nil
	}
	for _, entry := range append([]*pendingSplitAction(nil), t.actions...) {
		if entry == nil || entry.completed || entry.action.Type != "open_native_post" ||
			entry.action.RequestID != req.RequestID || entry.action.Source != req.Source || entry.action.URL != req.URL ||
			entry.brokerReady == nil || entry.brokerAttached {
			continue
		}
		if entry.readerPrepareCancel != nil {
			entry.readerPrepareCancel()
			entry.readerPrepareCancel = nil
		}
		result := splitActionResult{Error: "reader_broker_cancelled", Message: "Native reader click was canceled before helper attachment."}
		entry.completed, entry.completionResult = true, &result
		results = append(results, entry.activity.Result(result.OK, entry.readerForegroundVerified, entry.readerManualForegroundRequired))
		select {
		case entry.result <- result:
		default:
		}
		t.removeAction(entry)
		wake = true
	}
	t.mu.Unlock()
	if wake {
		t.notifyCapture()
	}
	for _, event := range results {
		event.Write()
	}
	return nil
}

func (t *splitCaptureTransport) pruneReaderBrokersLocked(now time.Time) {
	for id, conversation := range t.readerBrokers {
		if conversation == nil || (conversation.cancel == nil && !now.Before(conversation.expires)) {
			delete(t.readerBrokers, id)
		}
	}
}

func (t *splitCaptureTransport) readerBrokerCancelledLocked(req readerbroker.Request, now time.Time) bool {
	t.pruneReaderBrokersLocked(now)
	conversation := t.readerBrokers[req.RequestID]
	return conversation != nil && conversation.cancelled && conversation.source == req.Source && conversation.url == req.URL
}

// Called only after the separately owned Windows capture host is launched.
func (s *Server) SetSplitReaderPreparation(prepare func(context.Context, string) (func(context.Context) error, error)) {
	if s.splitCapture == nil {
		return
	}
	s.splitCapture.mu.Lock()
	defer s.splitCapture.mu.Unlock()
	s.splitCapture.prepareReader = prepare
}

// Source preparation records native lifetime only; it grants no foreground intent.
func (s *Server) SetSplitSourceWindowPreparation(prepare func(context.Context, string) error) {
	if s.splitCapture == nil {
		return
	}
	s.splitCapture.mu.Lock()
	defer s.splitCapture.mu.Unlock()
	s.splitCapture.prepareSourceWindow = prepare
}

func newSplitCaptureTransport() *splitCaptureTransport {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		panic(err)
	}
	return &splitCaptureTransport{key: hex.EncodeToString(secret[:]), wake: make(chan struct{}, 1), hostWake: make(chan struct{}), done: make(chan struct{}), actionTimeout: splitActionTimeout, readerBrokers: make(map[string]*readerBrokerConversation)}
}

// Wake hints never claim, carry or extend an action. The host's network callback
// can wake a suspended extension worker without a throttled page timer.
func (t *splitCaptureTransport) notifyCapture() {
	t.mu.Lock()
	close(t.hostWake)
	t.hostWake = make(chan struct{})
	t.mu.Unlock()
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

func (t *splitCaptureTransport) serveHostWake(w http.ResponseWriter, r *http.Request) error {
	if !t.authorized(r) {
		return apiError{Status: 403, Code: "capture_instance_mismatch", Message: "Capture wake rejected."}
	}
	t.mu.Lock()
	if t.closed || t.hostWakeStreams >= 4 {
		t.mu.Unlock()
		return apiError{Status: 503, Code: "capture_unavailable", Message: "Capture wake unavailable."}
	}
	t.hostWakeStreams++
	wake := t.hostWake
	t.mu.Unlock()
	defer func() { t.mu.Lock(); t.hostWakeStreams--; t.mu.Unlock() }()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	controller := http.NewResponseController(w)
	send := func() error {
		if _, err := io.WriteString(w, "wake\n"); err != nil {
			return err
		}
		return controller.Flush()
	}
	if err := send(); err != nil {
		return nil
	}
	// Reconnect on network completion, before the server's 130s write deadline.
	timer := time.NewTimer(90 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-wake:
			t.mu.Lock()
			if t.key != r.Header.Get("X-Aku-Capture-Instance") {
				t.mu.Unlock()
				return nil
			}
			wake = t.hostWake
			t.mu.Unlock()
			if err := send(); err != nil {
				return nil
			}
		case <-timer.C:
			return nil
		case <-t.done:
			return nil
		case <-r.Context().Done():
			return nil
		}
	}
}
func (t *splitCaptureTransport) authorized(r *http.Request) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return subtle.ConstantTimeCompare([]byte(t.key), []byte(r.Header.Get("X-Aku-Capture-Instance"))) == 1
}

// Invalidate the old process capability only after its owner has drained.
// Keep the transport stable for in-flight handlers; do not carry callbacks.
func (s *Server) RotateSplitCapture() error {
	t := s.splitCapture
	if t == nil {
		return errors.New("split capture unavailable")
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return errors.New("split capture closed")
	}
	for _, entry := range t.actions {
		if !entry.completed && !entry.readerObservationOnly {
			t.mu.Unlock()
			return captureruntime.ErrBusy
		}
	}
	// No observation can cross an owner change. Retire the waiting UI without
	// reporting an opening failure or waiting for the old worker to respond.
	for _, entry := range t.actions {
		if entry.readerObservationOnly && !entry.completed {
			entry.completed = true
			select {
			case entry.result <- splitActionResult{OK: true, Result: json.RawMessage(`{"readerContent":{"state":"left","readerMode":"reuse","reason":"owner_changed"}}`)}:
			default:
			}
		}
	}
	t.actions = nil
	t.key = hex.EncodeToString(secret[:])
	t.hostRecoveryGranted, t.hostBootstrapped = false, false
	s.captureStartup.Retire()
	t.prepareReader, t.prepareBrokerReader, t.prepareSourceWindow = nil, nil, nil
	t.directReader, t.directReaderReadiness = nil, nil
	t.sourceTrackingSupported, t.untrackedSourceOutcome, t.hostCloseSupported, t.hostOnlySupported = false, false, false, false
	s.engine.ResetCaptureHeartbeat()
	t.mu.Unlock()
	t.notifyCapture()
	return nil
}
func (t *splitCaptureTransport) close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.closed {
		t.closed = true
		t.cancelReaderBrokersLocked(time.Now())
		for _, entry := range t.actions {
			if entry != nil {
				entry.releaseProfile()
			}
		}
		t.actions = nil
		close(t.done)
	}
}

func (t *splitCaptureTransport) cancelReaderBrokersLocked(now time.Time) {
	for _, conversation := range t.readerBrokers {
		if conversation == nil {
			continue
		}
		if conversation.cancel != nil {
			conversation.cancel()
			conversation.cancel = nil
		}
		conversation.cancelled = true
		conversation.expires = now.Add(readerbroker.PreparationLifetime)
	}
}

// SplitCaptureStartURL identifies the launch tab without exposing the host key
// or starting the capture handshake before the runtime is bound.
func SplitCaptureStartURL(origin string) string {
	return strings.TrimSuffix(origin, "/") + "/split-capture-start#" + rand.Text()
}

// SplitCaptureLaunchURL is never logged; its fragment carries only an ephemeral
// bootstrap capability, not the persistent Bridge token or profile credentials.
func (s *Server) SplitCaptureLaunchURL(origin string) (string, error) {
	if s.splitCapture == nil {
		return "", errors.New("Windows capture split is disabled")
	}
	s.splitCapture.mu.Lock()
	defer s.splitCapture.mu.Unlock()
	return strings.TrimSuffix(origin, "/") + "/split-capture-host#" + s.splitCapture.key, nil
}
func splitCaptureOwnedRoute(r *http.Request) bool {
	p := strings.TrimSuffix(r.URL.Path, "/")
	return strings.HasPrefix(p, "/api/bridge/commands/") || strings.HasPrefix(p, "/api/bridge/media-recaptures/") || p == "/api/bridge/capture-surfaces/events" || strings.HasPrefix(p, "/api/bridge/split-capture/") || (strings.HasPrefix(p, "/api/operations/bridge/actions/") && strings.HasSuffix(p, "/accept"))
}
func linkedInDetailProbe(kind string) bool {
	return kind == "probe_linkedin_sidebar" || kind == "probe_linkedin_identity"
}

func validateSplitAction(a splitCaptureAction) error {
	switch a.Type {
	case "linkedin_comment":
		if a.Source != "linkedin" || !splitID(a.TimelineID) || a.URL != "" || a.ActorURL != "" || (a.LookupIntent != "manual" && a.LookupIntent != "on_open") {
			return errors.New("invalid comment request")
		}
	case "ping", "probe_source_sessions", "revoke_source_access", "configure_background":
	case "capture_journal":
		switch a.JournalOperation {
		case "status", "preview":
			if a.PreviewToken != "" {
				return errors.New("unexpected capture journal preview token")
			}
		case "archive":
			if _, err := hex.DecodeString(a.PreviewToken); len(a.PreviewToken) != 64 || err != nil || strings.ToLower(a.PreviewToken) != a.PreviewToken {
				return errors.New("invalid capture journal preview token")
			}
		default:
			return errors.New("unsupported capture journal operation")
		}
	case "open_source":
		if !splitSource(a.Source) {
			return errors.New("unsupported source")
		}
	case "open_native_post":
		if !splitSource(a.Source) || len(a.URL) == 0 || len(a.URL) > 4096 {
			return errors.New("invalid native post request")
		}
	case "dispatch":
		if !splitID(a.RunID) {
			return errors.New("invalid run ID")
		}
	case "release":
		if !splitID(a.LeaseID) || (a.Source != "" && !splitSource(a.Source)) {
			return errors.New("invalid capture lease")
		}
	case "probe_linkedin_sidebar", "probe_linkedin_identity":
		if a.Source != "linkedin" || !splitID(a.RecaptureID) || a.URL != "" {
			return errors.New("invalid LinkedIn detail observation")
		}
	case "media_recapture":
		if !splitID(a.RecaptureID) {
			return errors.New("invalid recapture ID")
		}
	case "reload_self":
		if !splitID(a.ActionID) {
			return errors.New("invalid reload action ID")
		}
	case "media_evidence":
		if len(a.CandidateIDs) > 100 {
			return errors.New("too many candidate IDs")
		}
		for _, id := range a.CandidateIDs {
			if !splitID(id) {
				return errors.New("invalid candidate ID")
			}
		}
	default:
		return errors.New("unsupported capture action")
	}
	return nil
}
func splitID(v string) bool {
	return len(v) > 0 && len(v) <= 256 && !strings.ContainsAny(v, "\r\n\x00")
}
func splitSource(v string) bool {
	return v == "x" || v == "linkedin" || v == "facebook" || v == "instagram"
}

func snapshotSplitActionQueue(actions []*pendingSplitAction) captureactivity.Queue {
	var snapshot captureactivity.Queue
	snapshot.Total = len(actions)
	for _, entry := range actions {
		if entry.claimed {
			snapshot.Claimed++
			continue
		}
		snapshot.Unclaimed++
		if entry.action.Type != "open_native_post" {
			continue
		}
		snapshot.NativeUnclaimed++
		if entry.brokerReady != nil && !entry.brokerAttached {
			snapshot.NativeWaitingBroker++
		} else {
			snapshot.NativeReady++
		}
	}
	return snapshot
}

func (s *Server) routeSplitCapture(w http.ResponseWriter, r *http.Request, p string) error {
	t := s.splitCapture
	if t == nil {
		return notFound("Windows capture split")
	}
	w.Header().Set("Cache-Control", "no-store")
	if strings.HasPrefix(p, commentActivePath) && r.Method == http.MethodGet {
		return t.commentActive(w, r, strings.TrimPrefix(p, commentActivePath))
	}
	if p == "/api/bridge/split-capture/startup-sample" && r.Method == http.MethodPost {
		return s.captureStartupSample(w, r)
	}
	if p == "/api/bridge/split-capture/host-recovery" && r.Method == http.MethodPost {
		return s.captureHostRecovery(w, r)
	}
	if p == "/api/bridge/split-capture/wake" && r.Method == http.MethodGet {
		return t.serveHostWake(w, r)
	}
	if p == "/api/bridge/split-capture/bootstrap" && r.Method == http.MethodPost {
		if !t.authorized(r) {
			return apiError{Status: 403, Code: "capture_instance_mismatch", Message: "Capture bootstrap rejected."}
		}
		var capability struct {
			SourceWindowLifetime      int `json:"sourceWindowLifetime"`
			CaptureHostClose          int `json:"captureHostClose"`
			CaptureHostOnlyRetirement int `json:"captureHostOnlyRetirement"`
		}
		if r.ContentLength != 0 {
			if err := readJSON(r, &capability); err != nil {
				return err
			}
		}
		token, err := s.store.BridgeToken(r.Context())
		if err != nil {
			return err
		}
		t.mu.Lock()
		if r.Header.Get("X-Aku-Capture-Instance") != t.key || t.closed {
			t.mu.Unlock()
			return apiError{Status: 403, Code: "capture_instance_mismatch", Message: "Capture bootstrap rejected."}
		}
		t.sourceTrackingSupported = capability.SourceWindowLifetime == 1
		t.hostBootstrapped = true
		t.hostCloseSupported = capability.CaptureHostClose == 1
		t.hostOnlySupported = capability.CaptureHostOnlyRetirement == 1 && capability.CaptureHostClose == 1
		hostOnlySupported := t.hostOnlySupported
		s.captureStartup.Bootstrap()
		t.mu.Unlock()
		return writeJSON(w, 200, map[string]any{"token": token, "instanceEpoch": s.engine.Epoch(), "protocolMajor": 2, "captureHostClose": capability.CaptureHostClose == 1, "captureHostOnlyRetirement": hostOnlySupported})
	}
	if err := s.requireBridge(r); err != nil {
		return err
	}
	if p == "/api/split-capture/reader-broker/cancel" && r.Method == http.MethodPost {
		if r.Header.Get("X-Aku-Split-Epoch") != s.engine.Epoch() {
			return apiError{Status: 409, Code: "capture_epoch_mismatch", Message: "AkuBrowser restarted; refresh the page."}
		}
		var req readerbroker.Request
		if err := readJSON(r, &req); err != nil {
			return err
		}
		if err := s.CancelReaderBroker(req); err != nil {
			return badRequest("Invalid native reader cancellation.")
		}
		return writeJSON(w, http.StatusOK, map[string]bool{"cancelled": true})
	}
	if strings.HasPrefix(p, "/api/bridge/split-capture/source/prepare/") && r.Method == http.MethodPost {
		id := strings.TrimPrefix(p, "/api/bridge/split-capture/source/prepare/")
		t.mu.Lock()
		var entry *pendingSplitAction
		for _, candidate := range t.actions {
			if candidate.action.ID == id && candidate.claimed && !candidate.completed && candidate.action.Type == "open_source" {
				entry = candidate
				break
			}
		}
		if t.closed || entry == nil || t.prepareSourceWindow == nil {
			t.mu.Unlock()
			return notFound("active source intent")
		}
		if entry.sourcePreparing {
			t.mu.Unlock()
			return apiError{Status: 409, Code: "source_intent_consumed", Message: "Source preparation was already claimed."}
		}
		entry.sourcePreparing = true
		prepare := t.prepareSourceWindow
		t.mu.Unlock()
		if err := prepare(r.Context(), "AkuBrowser source "+id); err != nil {
			return apiError{Status: 409, Code: "source_binding_rejected", Message: err.Error()}
		}
		t.mu.Lock()
		entry.sourcePrepared = true
		t.mu.Unlock()
		return writeJSON(w, 200, map[string]bool{"prepared": true})
	}
	if strings.HasPrefix(p, "/api/bridge/split-capture/reader/") && r.Method == http.MethodPost {
		parts := strings.Split(strings.TrimPrefix(p, "/api/bridge/split-capture/reader/"), "/")
		relayStarted := time.Now()
		if len(parts) != 2 || (parts[0] != "prepare" && parts[0] != "foreground" && parts[0] != "selected") {
			return notFound("reader intent")
		}
		var request struct {
			ObserveReuse          bool `json:"observeReuse"`
			SelectAfterForeground bool `json:"selectAfterForeground"`
			FirstOpen             bool `json:"firstOpen"`
		}
		if parts[0] == "foreground" && r.ContentLength != 0 {
			r.Body = http.MaxBytesReader(w, r.Body, 1024)
			if err := readJSON(r, &request); err != nil {
				return err
			}
		}
		t.mu.Lock()
		var entry *pendingSplitAction
		for _, candidate := range t.actions {
			if candidate.action.ID == parts[1] && candidate.claimed && candidate.action.Type == "open_native_post" {
				entry = candidate
				break
			}
		}
		if t.closed || entry == nil || (t.prepareReader == nil && t.prepareBrokerReader == nil) {
			t.mu.Unlock()
			return notFound("active reader intent")
		}
		if parts[0] == "selected" {
			// Release the UI gate only after the marker-to-post transition.
			// First opens retain the profile for the existing bounded blank retry.
			if entry.completed || !entry.readerSelectionPending || !entry.readerForegroundVerified || entry.foregroundReady == nil {
				t.mu.Unlock()
				return apiError{Status: 409, Code: "reader_selection_invalid", Message: "Reader selection was not pending."}
			}
			entry.readerSelectionPending = false
			if entry.readerFirstOpen {
				close(entry.foregroundReady)
				t.mu.Unlock()
				return writeJSON(w, 200, map[string]bool{"foreground": true, "observeFirst": true})
			}
			entry.releaseProfile()
			entry.readerObservationOnly = true
			close(entry.foregroundReady)
			t.mu.Unlock()
			return writeJSON(w, 200, map[string]bool{"foreground": true, "observeReuse": true})
		}
		if parts[0] == "foreground" {
			if entry.brokerReady != nil {
				select {
				case <-entry.brokerReady:
					if entry.directReader && entry.completed && entry.readerManualForegroundRequired &&
						entry.completionResult != nil && entry.completionResult.OK && !entry.readerManualForegroundReplyConsumed {
						entry.readerManualForegroundReplyConsumed = true
						t.mu.Unlock()
						return writeJSON(w, 200, map[string]any{
							"foreground": false, "manualRequired": true,
							"message": nativeReaderManualForegroundMessage,
						})
					}
					t.mu.Unlock()
					return apiError{Status: 409, Code: "reader_intent_consumed", Message: "Reader intent was already requested."}
				default:
					progress := entry.foregroundReady != nil && !entry.directReader
					entry.readerSelectionPending = request.SelectAfterForeground && progress
					entry.readerFirstOpen = entry.readerSelectionPending && request.FirstOpen
					entry.readerReuseRequested = request.ObserveReuse && !request.SelectAfterForeground && progress
					close(entry.brokerReady)
				}
				t.mu.Unlock()
				select {
				case err := <-entry.brokerDone:
					if err != nil {
						return apiError{Status: 409, Code: "reader_broker_rejected", Message: err.Error()}
					}
					t.mu.Lock()
					manualForegroundRequired := entry.readerManualForegroundRequired
					observing := entry.readerObservationOnly
					pending := entry.readerSelectionPending
					t.mu.Unlock()
					if manualForegroundRequired {
						return writeJSON(w, 200, map[string]any{
							"foreground": false, "manualRequired": true,
							"message": nativeReaderManualForegroundMessage,
						})
					}
					if pending {
						return writeJSON(w, 200, map[string]bool{"foreground": true, "selectionPending": true})
					}
					if observing {
						return writeJSON(w, 200, map[string]bool{"foreground": true, "observeReuse": true})
					}
					return writeJSON(w, 200, map[string]bool{"foreground": true})
				case <-r.Context().Done():
					return r.Context().Err()
				case <-time.After(readerbroker.Lifetime):
					return apiError{Status: 409, Code: "reader_broker_expired", Message: "The UI reader broker did not complete this click."}
				}
			}
			foreground := entry.readerForeground
			entry.readerForeground = nil // Consume before the native call; never replay.
			t.mu.Unlock()
			s.auditSplitAction(r.Context(), entry.action, "reader_foreground", "pending")
			if foreground == nil {
				s.auditSplitAction(r.Context(), entry.action, "reader_foreground", "rejected")
				captureactivity.ReaderRelay(s.logger, entry.action.ID, "foreground", relayStarted, "missing_intent")
				return apiError{Status: 409, Code: "reader_intent_consumed", Message: "Reader foreground intent is not available."}
			}
			if err := foreground(r.Context()); err != nil {
				s.auditSplitAction(r.Context(), entry.action, "reader_foreground", "rejected")
				captureactivity.ReaderRelay(s.logger, entry.action.ID, "foreground", relayStarted, "rejected")
				return apiError{Status: 409, Code: "reader_foreground_rejected", Message: err.Error()}
			}
			t.mu.Lock()
			entry.readerForegroundVerified = true
			t.mu.Unlock()
			s.auditSplitAction(r.Context(), entry.action, "reader_foreground", "accepted")
			captureactivity.ReaderRelay(s.logger, entry.action.ID, "foreground", relayStarted, "accepted")
			return writeJSON(w, 200, map[string]bool{"foreground": true})
		}
		if entry.readerPreparing {
			t.mu.Unlock()
			return apiError{Status: 409, Code: "reader_intent_consumed", Message: "Reader preparation was already claimed."}
		}
		entry.readerPreparing = true
		prepare := t.prepareReader
		prepareBroker := t.prepareBrokerReader
		prepareCtx, prepareCancel := context.WithCancel(r.Context())
		entry.readerPrepareCancel = prepareCancel
		t.mu.Unlock()
		defer prepareCancel()
		s.auditSplitAction(r.Context(), entry.action, "reader_prepare", "pending")
		var foreground func(context.Context) error
		var target readerbroker.Target
		var err error
		if prepareBroker != nil {
			target, foreground, err = prepareBroker(prepareCtx, "AkuBrowser reader "+entry.action.ID)
		} else {
			foreground, err = prepare(prepareCtx, "AkuBrowser reader "+entry.action.ID)
		}
		if err != nil {
			t.mu.Lock()
			entry.readerPrepareCancel = nil
			cancelled := entry.completed || t.closed
			t.mu.Unlock()
			if cancelled {
				return apiError{Status: 409, Code: "reader_broker_cancelled", Message: "Native reader click was canceled before helper attachment."}
			}
			s.auditSplitAction(r.Context(), entry.action, "reader_prepare", "rejected")
			captureactivity.ReaderRelay(s.logger, entry.action.ID, "prepare", relayStarted, "rejected")
			return apiError{Status: 409, Code: "reader_binding_rejected", Message: err.Error()}
		}
		t.mu.Lock()
		entry.readerPrepareCancel = nil
		if entry.completed || t.closed {
			t.mu.Unlock()
			return apiError{Status: 409, Code: "reader_broker_cancelled", Message: "Native reader click was canceled before helper attachment."}
		}
		entry.readerForeground = foreground
		entry.brokerTarget = target
		t.mu.Unlock()
		s.auditSplitAction(r.Context(), entry.action, "reader_prepare", "accepted")
		captureactivity.ReaderRelay(s.logger, entry.action.ID, "prepare", relayStarted, "accepted")
		return writeJSON(w, 200, map[string]bool{"prepared": true})
	}
	if p == "/api/split-capture/actions" && r.Method == http.MethodPost {
		if r.Header.Get("X-Aku-Split-Epoch") != s.engine.Epoch() {
			return apiError{Status: 409, Code: "capture_epoch_mismatch", Message: "AkuBrowser restarted; refresh the page."}
		}
		var a splitCaptureAction
		if err := readJSON(r, &a); err != nil {
			return err
		}
		if err := validateSplitAction(a); err != nil {
			return apiError{Status: 400, Code: "invalid_capture_action", Message: err.Error()}
		}
		if a.Type == "open_native_post" {
			req := readerbroker.Request{RequestID: a.RequestID, Source: a.Source, URL: a.URL}
			t.mu.Lock()
			cancelled := t.readerBrokerCancelledLocked(req, time.Now())
			t.mu.Unlock()
			if cancelled {
				return apiError{Status: 409, Code: "reader_broker_cancelled", Message: "Native reader click was canceled before queue admission."}
			}
		}
		// Quiet and native pilot commands have their own consumers. The
		// Bridge still owns heartbeat, permissions and other browser sources.
		if a.Type == "dispatch" {
			route, err := s.engine.RunCaptureCollector(r.Context(), a.RunID)
			if err != nil {
				return err
			}
			if route == collection.BackendQuiet || route == domain.CaptureDriverNativePilot {
				return writeJSON(w, 200, splitActionResult{OK: true, Result: json.RawMessage(`{}`)})
			}
		}
		if a.Type == "media_recapture" {
			job, err := s.store.MediaRecapture(r.Context(), a.RecaptureID)
			if err != nil {
				return err
			}
			route, err := store.CaptureCollector(job.Payload)
			if err != nil {
				return err
			}
			if route == collection.BackendQuiet || sidecarOwnsBrowserRecapture(job) {
				raw, err := json.Marshal(map[string]any{"recapture": job})
				if err != nil {
					return err
				}
				return writeJSON(w, 200, splitActionResult{OK: true, Result: raw})
			}
		}
		runtimeStatus := s.engine.CollectionRuntime()
		if a.Type == "linkedin_comment" {
			if runtimeStatus.NativeReaderOnly || runtimeStatus.Pending || runtimeStatus.State != captureruntime.Ready || runtimeStatus.Effective != "browser" || runtimeStatus.CollectionBorrowSource != "" {
				return s.commentBusy()
			}
			if err := s.prepareLinkedInComment(r.Context(), &a); err != nil {
				return err
			}
		}
		if linkedInDetailProbe(a.Type) {
			if s.config.Deployment.Mode != "development" || runtimeStatus.NativeReaderOnly || runtimeStatus.Pending ||
				runtimeStatus.State != captureruntime.Ready || runtimeStatus.Effective != "browser" ||
				runtimeStatus.ActiveLeases != 0 || runtimeStatus.CollectionBorrowSource != "" {
				return apiError{Status: 409, Code: "detail_probe_unavailable", Message: "An idle development Browser is required."}
			}
			target, err := s.store.LinkedInDetailProbeTarget(r.Context(), a.RecaptureID)
			if err != nil {
				return apiError{Status: 409, Code: "detail_target_unavailable", Message: "LinkedIn detail observation unavailable."}
			}
			a.URL = target
		}
		if a.Type == "capture_journal" && (runtimeStatus.NativeReaderOnly || runtimeStatus.Pending ||
			(runtimeStatus.Available && (runtimeStatus.State != captureruntime.Ready || runtimeStatus.Effective != "browser"))) {
			return apiError{Status: 409, Code: "browser_handoff_required", Message: "Capture journal maintenance requires the Browser capture owner."}
		}
		if passiveCollectorProbe(a.Type) && (runtimeStatus.NativeReaderOnly || (runtimeStatus.Available && runtimeStatus.State != captureruntime.Ready)) {
			return apiError{Status: 409, Code: "browser_handoff_required", Message: "Browser probe skipped while the capture owner is changing or a native reader is active."}
		}
		if runtimeStatus.Effective == "headless" {
			switch a.Type {
			case "release":
				return writeJSON(w, 200, splitActionResult{OK: true, Result: noOwnedSurfaceCleanupOutcome(a.LeaseID, a.Source)})
			case "dispatch", "configure_background":
				return writeJSON(w, 200, splitActionResult{OK: true, Result: json.RawMessage(`{}`)})
			case "media_recapture":
				job, err := s.store.MediaRecapture(r.Context(), a.RecaptureID)
				if err != nil {
					return err
				}
				raw, err := json.Marshal(map[string]any{"recapture": job})
				if err != nil {
					return err
				}
				return writeJSON(w, 200, splitActionResult{OK: true, Result: raw})
			case "media_evidence":
				return writeJSON(w, 200, splitActionResult{OK: true, Result: json.RawMessage(`{"evidence":[]}`)})
			case "ping", "probe_source_sessions", "reload_self":
				return apiError{Status: 409, Code: "browser_handoff_required", Message: "This operation requires browser mode; open the source or select Browser in Settings."}
			}
		}
		a.ID = domain.NewID("split")
		if a.Type == "open_native_post" && s.developmentNativeReaderClosed {
			if err := (readerbroker.Request{RequestID: a.RequestID, Source: a.Source, URL: a.URL}).Validate(); err != nil {
				return badRequest("Invalid native reader request.")
			}
			// The isolated frontend fixture exercises authenticated typed relay
			// admission without borrowing a profile or invoking native code.
			s.auditSplitAction(r.Context(), a, "result", "rejected")
			return apiError{Status: 409, Code: "development_native_activation_closed", Message: "QA frontend: native activation is disabled."}
		}
		if a.Type == "open_native_post" {
			defer captureactivity.BeginNativeReader(s.logger, "request", a.ID, "request_total").Total()
		}
		var releaseNativeAction func()
		if a.Type == "open_native_post" {
			// One bounded conversation includes both profile handoff and queue wait.
			readerCtx, cancel := context.WithTimeout(r.Context(), readerbroker.PreparationLifetime)
			defer cancel()
			r = r.WithContext(readerCtx)
			release, gateErr := s.beginNativeReaderAction(r.Context())
			if gateErr != nil {
				return apiError{Status: http.StatusConflict, Code: "native_reader_closing", Message: gateErr.Error()}
			}
			releaseNativeAction = sync.OnceFunc(release)
			defer releaseNativeAction()
		}
		entry := &pendingSplitAction{action: a, result: make(chan splitActionResult, 1)}
		// Sample before the reader itself borrows a lease.
		if a.Type == "open_native_post" && s.engine != nil {
			runtime := s.engine.CollectionRuntime()
			if runtime.ActiveLeases > 0 || runtime.CollectionBorrowSource != "" {
				entry.readerCollection = "active"
			} else if runtime.State == "ready" {
				entry.readerCollection = "idle"
			}
		}
		queued := false
		ordinaryXAction := a.Source == "x" && (a.Type == "open_source" || a.Type == "open_native_post") && s.engine.XUsesOrdinaryBrowserActions()
		if !ordinaryXAction && a.Source == "x" && s.engine.XDailyConfigured() && (a.Type == "open_source" || a.Type == "open_native_post" && s.engine.XCaptureStatus().EffectiveMode != "concurrent") {
			return apiError{Status: 409, Code: "x_concurrent_not_ready", Message: "X concurrent reader is not ready: batch-adapter-required"}
		}
		manualReader := !ordinaryXAction && a.Type == "open_native_post" && a.Source == "x" && s.engine.XConcurrentConfigured()
		if !manualReader && (linkedInDetailProbe(a.Type) || a.Type == "open_source" || a.Type == "open_native_post" || a.Type == "revoke_source_access") {
			borrow := s.engine.BorrowInteractiveCapture
			if a.Type == "open_native_post" {
				borrow = s.engine.BorrowNativeReader
			}
			if ordinaryXAction {
				borrow = func(ctx context.Context) (*captureruntime.Lease, func(), error) {
					return s.engine.BorrowXMainBrowserAction(ctx, a.Type == "open_native_post")
				}
			}
			var handoff *captureactivity.NativeReader
			if a.Type == "open_native_post" {
				handoff = captureactivity.BeginNativeReader(s.logger, "handoff", a.ID, "profile_handoff")
			}
			lease, release, err := borrow(r.Context())
			if handoff != nil {
				handoff.Finish(err)
			}
			if err != nil {
				return apiError{Status: 409, Code: "interactive_handoff_unavailable", Message: err.Error()}
			}
			entry.runtimeLease, entry.interactionRelease = lease, release
			// Before queue ownership begins, every validation failure must return
			// the borrowed profile intent. Once queued, normal action drain owns it.
			defer func() {
				if !queued && entry.interactionRelease != nil {
					entry.runtimeLease.Release()
					entry.interactionRelease()
					entry.interactionRelease = nil
				}
			}()
		}
		t.mu.Lock()
		if a.Type == "open_native_post" && t.readerBrokerCancelledLocked(readerbroker.Request{RequestID: a.RequestID, Source: a.Source, URL: a.URL}, time.Now()) {
			t.mu.Unlock()
			return apiError{Status: 409, Code: "reader_broker_cancelled", Message: "Native reader click was canceled before queue admission."}
		}
		if t.directReader != nil && a.Type != "open_native_post" {
			t.mu.Unlock()
			switch a.Type {
			case "release":
				return writeJSON(w, 200, splitActionResult{OK: true, Result: noOwnedSurfaceCleanupOutcome(a.LeaseID, a.Source)})
			case "dispatch", "configure_background":
				return writeJSON(w, 200, splitActionResult{OK: true, Result: json.RawMessage(`{}`)})
			case "media_evidence":
				return writeJSON(w, 200, splitActionResult{OK: true, Result: json.RawMessage(`{"evidence":[]}`)})
			default:
				return apiError{Status: 409, Code: "browser_handoff_required", Message: "Close native post windows before using the Browser collector."}
			}
		}
		if a.Type == "open_native_post" && (manualReader || t.prepareBrokerReader != nil || t.directReader != nil) {
			if err := (readerbroker.Request{RequestID: a.RequestID, Source: a.Source, URL: a.URL}).Validate(); err != nil {
				t.mu.Unlock()
				return badRequest("Native reader requires an explicit UI broker click.")
			}
			for _, old := range t.actions {
				if old.action.RequestID == a.RequestID {
					t.mu.Unlock()
					return badRequest("Reader click was already queued.")
				}
			}
			entry.brokerReady = make(chan struct{})
			entry.brokerDone = make(chan error, 1)
			entry.directReader = manualReader || t.directReader != nil
			if !entry.directReader && r.Header.Get("X-Aku-Reader-Progress") == "foreground" {
				entry.foregroundReady = make(chan struct{})
			}
		}
		if a.Type == "linkedin_comment" && (t.commentContended(nil) || (t.runtime == nil && runtimeStatus.ActiveLeases != 0)) {
			t.mu.Unlock()
			return s.commentBusy()
		}
		if t.closed || len(t.actions) >= splitActionLimit {
			t.mu.Unlock()
			return apiError{Status: 503, Code: "capture_unavailable", Message: "Capture transport is unavailable or busy."}
		}
		if !manualReader && t.runtime != nil && entry.runtimeLease == nil {
			lease, err := t.runtime.Acquire()
			if err != nil {
				t.mu.Unlock()
				return apiError{Status: 503, Code: "capture_runtime_unavailable", Message: "Capture runtime is not accepting actions."}
			}
			entry.runtimeLease = lease
		}
		entry.queuedAt = time.Now()
		t.actions = append(t.actions, entry)
		queued = true
		var admission captureactivity.Event
		if a.Type == "open_native_post" {
			entry.activity, admission = captureactivity.AdmitSplitAction(s.logger, a.ID, a.RequestID, entry.queuedAt, snapshotSplitActionQueue(t.actions))
		}
		actionTimeout := t.actionTimeout
		queuedAudit, queuedAuditReady := s.splitActionAuditRecord(entry.action, "queued", "accepted")
		directPrepare := t.directReader
		t.mu.Unlock()
		if queuedAuditReady {
			s.persistSplitActionAudit(r.Context(), queuedAudit)
		}
		if entry.directReader {
			go s.runDirectNativeReader(r.Context(), t, entry, directPrepare)
		}
		defer func() {
			t.mu.Lock()
			defer t.mu.Unlock()
			if t.runtime != nil && entry.claimed && !entry.completed && !entry.readerObservationOnly && !t.closed {
				entry.detached = true
				return
			}
			t.removeAction(entry)
		}()
		t.notifyCapture()
		timeout := actionTimeout
		if timeout <= 0 {
			timeout = splitActionTimeout
		}
		if entry.brokerReady != nil {
			timeout = readerbroker.PreparationLifetime
		}
		if a.Type == "linkedin_comment" && timeout > 12*time.Second {
			timeout = 12 * time.Second
		}
		endWait := func(outcome captureactivity.WaitOutcome) {
			if a.Type == "linkedin_comment" && s.logger != nil {
				s.logger.Printf("linkedin_comment phase=wait reason=%s elapsed_ms=%d", outcome, time.Since(entry.queuedAt).Milliseconds())
			}
			t.mu.Lock()
			event := entry.activity.WaitEnded(outcome)
			t.mu.Unlock()
			event.Write()
		}
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		admission.Write()
		return waitSplitResult(w, r, entry, t.done, timer.C, releaseNativeAction, endWait)
	}
	if p == "/api/bridge/split-capture/next" && r.Method == http.MethodGet {
		poll := captureactivity.BeginPoll(s.logger, domain.NewID("splitpoll"))
		finishPoll := func(outcome string, action *splitCaptureAction) {
			if s.logger == nil {
				return
			}
			t.mu.Lock()
			snapshot := snapshotSplitActionQueue(t.actions)
			t.mu.Unlock()
			var actionID, requestID string
			if action != nil {
				actionID = action.ID
				if action.Type == "open_native_post" {
					requestID = action.RequestID
				}
			}
			poll.End(outcome, snapshot, actionID, requestID)
		}
		timer := time.NewTimer(20 * time.Second)
		defer timer.Stop()
		for {
			t.mu.Lock()
			if t.key != r.Header.Get("X-Aku-Capture-Instance") {
				t.mu.Unlock()
				finishPoll("owner_changed", nil)
				return apiError{Status: 409, Code: "capture_instance_mismatch", Message: "Capture owner changed."}
			}
			for _, entry := range t.actions {
				if !entry.directReader && !entry.claimed && (entry.brokerReady == nil || entry.brokerAttached) {
					entry.claimed = true
					action := entry.action
					sourceLifetime := action.Type == "open_source" && t.prepareSourceWindow != nil
					hostClose := t.hostCloseSupported
					hostOnly := t.hostOnlySupported
					claimAudit, claimAuditReady := s.splitActionAuditRecord(action, "claimed", "accepted")
					t.mu.Unlock()
					if claimAuditReady {
						s.persistSplitActionAudit(r.Context(), claimAudit)
					}
					finishPoll("claimed", &action)
					return writeJSON(w, 200, map[string]any{"instanceEpoch": s.engine.Epoch(), "action": action, "sourceWindowLifetime": sourceLifetime, "captureHostClose": hostClose, "captureHostOnlyRetirement": hostOnly, "readerNavigation": action.Type == "open_native_post", "readerReuseTrace": action.Type == "open_native_post"})
				}
			}
			t.mu.Unlock()
			select {
			case <-t.wake:
			case <-s.engine.BridgeWake():
				t.mu.Lock()
				current := t.key == r.Header.Get("X-Aku-Capture-Instance")
				t.mu.Unlock()
				if !current {
					continue
				}
				finishPoll("dispatch_wake", nil)
				w.Header().Set("X-Aku-Dispatch-Wake", s.engine.Epoch())
				w.WriteHeader(http.StatusNoContent)
				return nil
			case <-timer.C:
				finishPoll("idle_timeout", nil)
				w.WriteHeader(204)
				return nil
			case <-t.done:
				finishPoll("transport_stopped", nil)
				w.WriteHeader(410)
				return nil
			case <-r.Context().Done():
				finishPoll("client_cancelled", nil)
				return r.Context().Err()
			}
		}
	}
	if strings.HasPrefix(p, "/api/bridge/split-capture/results/") && r.Method == http.MethodPost {
		id := strings.TrimPrefix(p, "/api/bridge/split-capture/results/")
		var envelope struct {
			splitActionResult
			ReaderNavigation json.RawMessage `json:"readerNavigation"`
			ReaderReuseTrace json.RawMessage `json:"readerReuseTrace"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if err := readJSON(r, &envelope); err != nil {
			return err
		}
		result := envelope.splitActionResult
		var navigationEvent, resultEvent captureactivity.Event
		var reuseEvents []captureactivity.Event
		var commentResult bool
		t.mu.Lock()
		defer func() {
			t.mu.Unlock()
			if commentResult {
				s.logCommentResult(result)
			}
			for _, e := range reuseEvents {
				e.Write()
			}
			navigationEvent.Write()
			resultEvent.Write()
		}()
		for _, entry := range t.actions {
			if t.key != r.Header.Get("X-Aku-Capture-Instance") {
				return apiError{Status: 409, Code: "capture_instance_mismatch", Message: "Capture owner changed."}
			}
			if entry.action.ID == id && entry.claimed {
				if entry.directReader {
					return notFound("Bridge capture action")
				}
				if entry.completed {
					return apiError{Status: 409, Code: "capture_result_duplicate", Message: "Capture result was already received."}
				}
				if entry.action.Type == "linkedin_comment" {
					result = validatedCommentResult(entry.action, result)
					commentResult = true
				}
				if entry.action.Type == "open_source" && result.OK && !entry.sourcePrepared {
					t.untrackedSourceOutcome = true
				}
				if entry.action.Type == "open_native_post" {
					if result.OK && entry.readerSelectionPending {
						result = splitActionResult{OK: false, Message: "Native reader post selection was not confirmed."}
					} else if result.OK && !entry.readerForegroundVerified {
						// Deliver a terminal failure to the waiting UI, rather than
						// rejecting this POST and leaving it waiting for a timeout.
						result = splitActionResult{OK: false, Message: "Native reader foreground was not verified. Reload AkuBridge to load the current runtime, then retry Open native post."}
					}
				}
				if entry.action.Type == "open_native_post" {
					s.auditReaderResult(r.Context(), entry, result)
				} else if entry.action.Type == "open_source" {
					outcome := "rejected"
					if result.OK {
						outcome = "accepted"
					}
					s.auditSplitAction(r.Context(), entry.action, "result", outcome)
				}
				select {
				case entry.result <- result:
					if entry.action.Type == "reload_self" && !result.OK {
						s.engine.RejectBridgeReload(entry.action.ActionID, result.Error)
					}
					entry.completed = true
					entry.completionResult = &result
					if entry.action.Type == "open_native_post" {
						navigationEvent = captureactivity.BridgeReaderNavigation(s.logger, id, envelope.ReaderNavigation)
						reuseEvents = captureactivity.BridgeReaderReuse(s.logger, id, envelope.ReaderReuseTrace)
					}
					resultEvent = entry.activity.Result(result.OK, entry.readerForegroundVerified, entry.readerManualForegroundRequired)
					entry.releaseProfile()
					if entry.detached {
						t.removeAction(entry)
					}
					w.WriteHeader(204)
					return nil
				default:
					return apiError{Status: 409, Code: "capture_result_duplicate", Message: "Capture result was already received."}
				}
			}
		}
		return notFound("capture action")
	}
	return notFound("capture route")
}

func (s *Server) serveSplitCaptureAsset(w http.ResponseWriter, r *http.Request) bool {
	if s.splitCapture == nil {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	switch r.URL.Path {
	case "/split-source-intent":
		id := r.URL.Query().Get("id")
		s.splitCapture.mu.Lock()
		allowed := false
		for _, entry := range s.splitCapture.actions {
			if entry.claimed && !entry.completed && entry.action.ID == id && entry.action.Type == "open_source" {
				allowed = true
				break
			}
		}
		s.splitCapture.mu.Unlock()
		if !allowed {
			http.NotFound(w, r)
			return true
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><html><head><title>"+html.EscapeString("AkuBrowser source "+id)+"</title></head><body>Opening source…</body></html>")
		return true
	case "/split-reader-intent":
		id := r.URL.Query().Get("id")
		s.splitCapture.mu.Lock()
		allowed := false
		for _, entry := range s.splitCapture.actions {
			if entry.claimed && entry.action.ID == id && entry.action.Type == "open_native_post" {
				allowed = true
				break
			}
		}
		s.splitCapture.mu.Unlock()
		if !allowed {
			http.NotFound(w, r)
			return true
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><html><head><title>"+html.EscapeString("AkuBrowser reader "+id)+"</title></head><body>Opening native post…</body></html>")
		return true
	case "/native-reader-idle":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><title>AkuBrowser native reader</title><p>Opening native post…</p>")
		return true
	case "/split-ui-bridge.js":
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write(splitUIBridge)
		return true
	case "/split-capture-recovery.js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write(captureRecoveryScript)
		return true
	case "/split-capture-startup.js":
		if s.captureStartup == nil {
			http.NotFound(w, r)
			return true
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write(captureStartupScript)
		return true
	case "/split-capture-start":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><title>AkuBrowser capture startup</title>")
		return true
	case "/split-capture-host":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		script := `<script defer src="/split-capture-recovery.js"></script>`
		if number := s.captureStartup.HostServed(); number != 0 {
			script += `<script defer src="/split-capture-startup.js" data-document="` + strconv.Itoa(number) + `"></script>`
		}
		_, _ = io.WriteString(w, `<!doctype html><html><head><title>AkuBrowser capture host</title>`+script+`</head><body><h1>Experimental capture host</h1><p id="split-capture-status" role="status">Waiting for the capture extension. If this message remains, update or reload AkuBridge in this capture profile, then restart AkuBrowser.</p><p>This separate Windows browser owns your source sign-ins. Keep this minimized window open while AkuBrowser runs. Closing its last window stops the app. Source permission and sign-in windows open here only when requested.</p></body></html>`)
		return true
	case "/", "/index.html":
		data, err := embeddedAssets.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "UI unavailable", 500)
			return true
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, strings.Replace(string(data), "</head>", `<script src="/split-ui-bridge.js"></script></head>`, 1))
		return true
	}
	return false
}
