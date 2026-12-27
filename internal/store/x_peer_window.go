package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Consider only the oldest pending peer in this batch. A queued command
// consumes no budget. Forecast a repeat only from two or more successful
// captures of that source, using the shortest duration to limit false stops.
func xPeerCost(b capturebudget.Batch, now time.Time) (string, int64, int64) {
	var peer capturebudget.Command
	var spent int64
	active := false
	for _, c := range b.Commands {
		if !c.Claimed.IsZero() {
			end := c.End
			if end.IsZero() {
				active = true
				end = now
			}
			spent += max(0, end.Sub(c.Claimed).Milliseconds())
		} else if c.Status == "queued" && c.Source != string(domain.SourceX) &&
			(peer.Queued.IsZero() || c.Queued.Before(peer.Queued)) {
			peer = c
		}
	}
	left := capturebudget.BrowserMS - spent
	if active || peer.Source == "" {
		return "", left, 0
	}
	count, shortest := 0, capturebudget.BrowserMS
	for _, c := range b.Commands {
		if c.Source == peer.Source && c.Status == "completed" && !c.Claimed.IsZero() && !c.End.After(now) {
			count++
			shortest = min(shortest, c.End.Sub(c.Claimed).Milliseconds())
		}
	}
	if count < 2 || shortest <= 0 {
		return "", left, 0
	}
	return peer.Source, left, shortest
}

func (s *Store) checkXPeerWindow(ctx context.Context, tx *sql.Tx, runID string, b capturebudget.Batch, policy batchbehavior.Policy, now, earliest time.Time, w FollowUpWindow) (FollowUpWindow, error) {
	source, left, estimate := xPeerCost(b, now)
	if left < w.MinimumMS {
		w.Stop = "insufficient_capture_window"
		return w, nil
	}
	if source == "" || left-estimate >= w.MinimumMS || !earliest.After(now) {
		return w, nil
	}
	// Ignore a competing request if it cannot start before X or cannot
	// receive the estimated duration under its own remaining grant.
	peer := domain.Source(source)
	pacing, err := s.captureBehaviorDecision(ctx, tx, peer, policy)
	if err != nil || (!pacing.Allowed && pacing.NotBefore.IsZero()) || !pacing.NotBefore.Before(earliest) {
		return w, err
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT c.payload_json FROM bridge_commands c
 JOIN runs r ON r.id=c.run_id WHERE r.session_id=(SELECT session_id FROM runs WHERE id=?)
 AND r.source=? AND r.status='waiting_for_bridge' AND c.status='queued'
 AND c.type='collect_visible' ORDER BY c.created_at,c.rowid LIMIT 1`, runID, source).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return w, nil
	}
	if err != nil {
		return w, err
	}
	payload, err := decodeCapturePayload(raw)
	if err != nil {
		return w, nil
	}
	req, err := adapterRequest(peer, payload)
	if err != nil || req.Delivery.Seq <= 1 {
		return w, nil
	}
	start := now
	if pacing.NotBefore.After(start) {
		start = pacing.NotBefore
	}
	d, err := b.Claim(req, start)
	if err == nil && d.Reason == "fits" && d.GrantMS >= estimate {
		w.PeerEstimateMS = estimate
		w.Stop = "x_peer_window_estimate"
	}
	return w, nil
}
