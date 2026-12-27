package store

import (
	"context"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type FollowUpWindow struct {
	WaitMS, MinimumMS int64
	PeerEstimateMS    int64
	Stop              string
}

// X reuses the tab. Reserve five seconds (observed captures took 4.3s)
// or the configured settle sequence plus one second for dispatch and extraction.
// LinkedIn v2 owns its adaptive recovery and can return a partial frame.
func minimumFollowUpMS(source domain.Source, payload map[string]any) int64 {
	if source != domain.SourceX && source != domain.SourceInstagram {
		return 1000
	}
	cursor, _ := payload["continuation"].(map[string]any)
	settles := integerValue(cursor["settleMs"]) + integerValue(payload["scrolls"])*integerValue(payload["scrollSettleMs"])
	if source == domain.SourceInstagram {
		return 1000 + int64(settles)
	}
	return max(int64(5000), 1000+int64(settles))
}

// Project the earliest permitted claim. The wait consumes elapsed time only.
// Never reserve capacity here. Claim recomputes the budget after actual pacing.
func (s *Store) FollowUpWindow(ctx context.Context, id string, source domain.Source, policy batchbehavior.Policy, payload map[string]any) (FollowUpWindow, error) {
	var w FollowUpWindow
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return w, err
	}
	defer tx.Rollback()
	pacing, err := s.captureBehaviorDecision(ctx, tx, source, policy)
	if err != nil {
		return w, err
	}
	b, err := adapterBudget(ctx, tx, id)
	if err != nil {
		return w, err
	}
	now := s.Now()
	w, err = projectFollowUp(b, source, pacing, now, payload)
	if err != nil || w.Stop != "" || source != domain.SourceX || payload["adapterGrant"] == nil {
		return w, err
	}
	return s.checkXPeerWindow(ctx, tx, id, b, policy, now, pacing.NotBefore, w)
}

func projectFollowUp(b capturebudget.Batch, source domain.Source, pacing batchbehavior.Decision, now time.Time, payload map[string]any) (FollowUpWindow, error) {
	var w FollowUpWindow
	earliest := now
	if pacing.NotBefore.After(now) {
		earliest = pacing.NotBefore
	}
	w.MinimumMS = minimumFollowUpMS(source, payload)
	w.WaitMS = earliest.Sub(now).Milliseconds()
	if earliest.Add(time.Duration(w.MinimumMS) * time.Millisecond).After(b.Start.Add(time.Duration(capturebudget.DeadlineMS) * time.Millisecond)) {
		w.Stop = "insufficient_capture_window"
		return w, nil
	}
	var d capturebudget.Decision
	var err error
	if source == domain.SourceX && payload["adapterGrant"] != nil {
		req, decodeErr := adapterRequest(source, payload)
		if decodeErr != nil {
			return w, decodeErr
		}
		d, err = b.Claim(req, earliest)
	} else {
		d, err = capturebudget.Admission(b, string(source), earliest)
	}
	if err != nil {
		return w, err
	}
	// An active peer can finish before claim. Its final usage is unknown.
	if d.Reason == "capture_active" {
		return w, nil
	}
	if d.Reason != "fits" {
		w.Stop = d.Reason
	} else if d.GrantMS < w.MinimumMS {
		w.Stop = "insufficient_capture_window"
	}
	return w, nil
}
