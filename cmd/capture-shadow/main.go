// Command capture-shadow compares the first capture opportunity without
// running the engine, claiming commands, calling providers or changing settings.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/captureschedule"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

type record struct {
	Mode                      string
	AsOf                      time.Time
	ConditionalOnBridgeAccess bool
	Shadow                    captureschedule.Shadow
	Observed                  *store.CaptureOutcome `json:",omitempty"`
	Comparison                string
	// Compare against actual cumulative work only after the outcome arrives.
	ProposedGrantCheck string `json:",omitempty"`
}

// Read only the pacing configuration. Never bootstrap a runtime or load credentials.
func pacing(path string) (batchbehavior.Policy, error) {
	var cfg struct {
		Capture struct{ Behavior *config.CaptureBehaviorConfig }
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return batchbehavior.Policy{}, err
	}
	if err = json.Unmarshal(data, &cfg); err != nil || cfg.Capture.Behavior == nil {
		return batchbehavior.Policy{}, errors.New("missing or invalid capture behavior")
	}
	b := cfg.Capture.Behavior.Effective()
	if err = b.Validate(); err != nil {
		return batchbehavior.Policy{}, err
	}
	return batchbehavior.Policy{Enabled: b.Enabled, Interval: time.Duration(b.MinCaptureIntervalMS) * time.Millisecond, Jitter: time.Duration(b.AdditionalJitterMS) * time.Millisecond, BackoffBase: time.Duration(b.TemporaryBackoffBaseMS) * time.Millisecond, BackoffMax: time.Duration(b.TemporaryBackoffMaxMS) * time.Millisecond}, nil
}

// Prior batches lack historical permission and pause snapshots. Reconstructed
// projections assume clear first turns and are distinct from prospective ones.
func forecast(ctx context.Context, s *store.Store, at time.Time, order []domain.Source, daily, automatic int64, policy batchbehavior.Policy, live bool) (record, error) {
	r := record{Mode: "as_of", AsOf: at, ConditionalOnBridgeAccess: true, Comparison: "pending"}
	if live {
		r.Mode = "prospective"
	}
	p, err := s.CaptureProfiles(ctx, at)
	if err != nil {
		return r, err
	}
	snap := captureschedule.Snapshot{Now: at, Budget: capturebudget.Batch{Start: at, DailyLeft: daily, AutomaticLeft: automatic}}
	if policy.Enabled {
		snap.ExpectedSpacing = policy.Interval + policy.Jitter/2
	}
	for _, src := range order {
		if !domain.SupportsAdapterDelivery(src) {
			return r, errors.New("unsupported adapter")
		}
		pace := batchbehavior.Decision{Allowed: true}
		if live {
			pace, err = s.CaptureBehaviorDecision(ctx, src, policy)
			if err != nil {
				return r, err
			}
			if !pace.Allowed {
				r.Comparison = "not_ready"
				return r, nil
			}
		}
		k := string(src)
		g := capturebudget.Offer("shadow", k, at)
		snap.Budget.Sources = append(snap.Budget.Sources, k)
		snap.Offers = append(snap.Offers, captureschedule.Offer{Permitted: true, Pacing: pace, Request: capturebudget.ClaimRequest{Source: k, Grant: &g, Delivery: capturebudget.Delivery{Seq: 1}}})
	}
	r.Shadow = captureschedule.Compare(snap, p)
	if r.Shadow.Recommended == "" {
		r.Comparison = "not_ready"
	}
	if live {
		r.AsOf = time.Now().UTC()
	}
	return r, nil
}

func match(r record, order []domain.Source, x store.CaptureOutcome) record {
	r.Observed = &x
	r.Comparison = "not_comparable"
	if !x.Compatible || !slices.Equal(order, x.Order) || r.Shadow.Recommended == "" || x.Actual == "" || min(x.DailyLeft, x.AutomaticLeft) <= capturebudget.SharedReserve {
		return r
	}
	if r.Mode == "prospective" && (!x.Start.After(r.AsOf) || x.Start.Sub(r.AsOf) > 30*time.Minute) {
		return r
	}
	r.Comparison = "different"
	if r.Shadow.Recommended == x.Actual {
		r.Comparison = "same"
	}
	if r.Shadow.GrantMS > 0 {
		r.ProposedGrantCheck = "unknown"
		if v, ok := x.BySource[r.Shadow.Proposed]; ok && x.CompleteReceipt && v.Commands > 0 {
			r.ProposedGrantCheck = "fits_observed_work"
			if v.BrowserMS > r.Shadow.GrantMS || v.Keys > r.Shadow.GrantKeys {
				r.ProposedGrantCheck = "observed_work_exceeds_grant"
			}
		}
	}
	return r
}

func run(ctx context.Context, db string, policy batchbehavior.Policy, recent int, wait time.Duration, out *json.Encoder) error {
	if db == "" || recent < 0 || recent > 30 || wait < 0 || wait > 30*time.Minute {
		return errors.New("require -db, 0..30 recent samples and 0..30m wait")
	}
	s, err := store.OpenReadOnly(filepath.ToSlash(db))
	if err != nil {
		return err
	}
	defer s.Close()
	if recent > 0 {
		rows, err := s.RecentCaptureOutcomes(ctx, recent)
		if err != nil {
			return err
		}
		for _, x := range rows {
			r := record{Mode: "as_of", AsOf: x.Start, ConditionalOnBridgeAccess: true}
			if x.Compatible {
				r, err = forecast(ctx, s, x.Start, x.Order, x.DailyLeft, x.AutomaticLeft, policy, false)
				if err != nil {
					return err
				}
			}
			if err = out.Encode(match(r, x.Order, x)); err != nil {
				return err
			}
		}
	}
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return err
	}
	if cfg.CollectionMode != "browser" || len(cfg.ActiveSources) < 2 {
		return errors.New("requires ordinary multi-source browser collection")
	}
	usage, err := s.AutoUpdateBudgetUsage(ctx)
	if err != nil {
		return err
	}
	daily := int64(cfg.AutoUpdateDailyTokenBudget)
	automatic := daily * int64(100-cfg.AutoUpdateManualReservePct) / 100
	r, err := forecast(ctx, s, time.Now().UTC(), cfg.ActiveSources, max(0, daily-usage.QuotaTotal), max(0, automatic-usage.QuotaAutomatic), policy, true)
	if err != nil {
		return err
	}
	if err = out.Encode(r); err != nil || wait == 0 || r.Comparison != "pending" {
		return err
	}
	// No transaction remains open between reads. Never trigger a batch.
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			r.Comparison = "no_sample"
			return out.Encode(r)
		case <-t.C:
			rows, err := s.RecentCaptureOutcomes(ctx, 1)
			if err != nil {
				return err
			}
			if len(rows) > 0 && rows[0].Start.After(r.AsOf) {
				return out.Encode(match(r, cfg.ActiveSources, rows[0]))
			}
		}
	}
}
func main() {
	db := flag.String("db", "", "Existing local Sidecar database (read only)")
	path := flag.String("config", "config/sidecar.json", "Sidecar config for pacing assumptions")
	recent := flag.Int("recent", 0, "Reconstruct up to 30 completed or failed prepared sessions before forecasting")
	wait := flag.Duration("wait", 0, "Wait up to 30m for one natural outcome")
	flag.Parse()
	policy, err := pacing(*path)
	if err == nil {
		err = run(context.Background(), *db, policy, *recent, *wait, json.NewEncoder(os.Stdout))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
