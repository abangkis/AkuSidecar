package engine

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

const comparisonDeadline = 100 * time.Millisecond
const comparisonRetention = 15 * time.Minute

// ComparisonResult contains counts only. Current has already committed before
// a comparison can start. Missing sources must be checked against run status.
type ComparisonResult struct {
	Status         string `json:"status"`
	Candidates     int    `json:"candidates"`
	Current        int    `json:"current"`
	New            int    `json:"new"`
	Added          int    `json:"added"`
	Removed        int    `json:"removed"`
	LostPromotions int    `json:"lostPromotions"`
	LostProtected  int    `json:"lostProtected"`
	SnapshotUS     int64  `json:"snapshotUs"`
	ElapsedUS      int64  `json:"elapsedUs"`
}

type comparisonInput struct {
	signals    []preference.Signal
	candidates []domain.CandidateAssessment
	options    selection.Options
	current    map[string]domain.SelectionDecision
}

type comparisonWorker func(context.Context, comparisonInput) ComparisonResult

// Never queue behind a stuck worker. Slots belong to the engine, not a
// particular trial. Timeout discards the result without releasing its slot.
type passiveComparison struct {
	mu      sync.Mutex
	trial   *comparisonTrial
	workers int
	worker  comparisonWorker
}

type comparisonTrial struct {
	id      string
	ctx     context.Context
	cancel  context.CancelFunc
	results map[domain.Source]ComparisonResult
}

func (p *passiveComparison) begin(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.trial != nil {
		p.trial.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), comparisonRetention)
	t := &comparisonTrial{id, ctx, cancel, map[domain.Source]ComparisonResult{}}
	p.trial = t
	context.AfterFunc(ctx, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.trial == t {
			p.trial = nil
		}
	})
}

func (p *passiveComparison) clear(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.trial == nil || (id != "" && id != p.trial.id) {
		return false
	}
	p.trial.cancel()
	p.trial = nil
	return true
}

func (e *Engine) DeleteComparison(id string) bool { return id != "" && e.comparison.clear(id) }

func (p *passiveComparison) matches(id string) bool {
	return p.trial != nil && p.trial.id == id && p.trial.ctx.Err() == nil
}
func (p *passiveComparison) enabled(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.matches(id)
}

func (e *Engine) Comparison(id string) map[domain.Source]ComparisonResult {
	p := &e.comparison
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.matches(id) {
		return nil
	}
	return maps.Clone(p.trial.results)
}

func (p *passiveComparison) empty(run domain.Run) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.matches(run.SessionID) {
		p.trial.results[run.Source] = ComparisonResult{Status: "empty"}
	}
}

func snapshotComparison(signals []preference.Signal, b recommendation.Batch, current []domain.ScoredAssessment) comparisonInput {
	in := comparisonInput{signals: slices.Clone(signals), candidates: slices.Clone(b.Candidates), options: b.Options, current: make(map[string]domain.SelectionDecision, len(current))}
	in.options.ExcludedEvidence = maps.Clone(b.Options.ExcludedEvidence)
	in.options.ProtectedEvidence = maps.Clone(b.Options.ProtectedEvidence)
	for i, s := range in.signals {
		in.signals[i].Tags = slices.Clone(s.Tags)
		in.signals[i].Facets = slices.Clone(s.Facets)
		if s.Reason != nil {
			reason := *s.Reason
			in.signals[i].Reason = &reason
		}
	}
	for i, c := range in.candidates {
		in.candidates[i].TopicTags = slices.Clone(c.TopicTags)
		in.candidates[i].TopicFacets = slices.Clone(c.TopicFacets)
		in.candidates[i].Rationale = ""
	}
	for _, s := range current {
		in.current[s.Assessment.EvidenceKey] = *s.Decision
	}
	return in
}

func (p *passiveComparison) observe(run domain.Run, signals []preference.Signal, b recommendation.Batch, current []domain.ScoredAssessment) {
	started := time.Now()
	p.mu.Lock()
	if !p.matches(run.SessionID) {
		p.mu.Unlock()
		return
	}
	t, worker := p.trial, p.worker
	source := run.Source
	if _, exists := t.results[source]; exists {
		p.mu.Unlock()
		return
	}
	if p.workers >= 2 {
		t.results[source] = ComparisonResult{Status: "capacity"}
		p.mu.Unlock()
		return
	}
	p.workers++
	t.results[source] = ComparisonResult{Status: "pending"}
	p.mu.Unlock()
	if worker == nil {
		worker = compareRepeated
	}
	in := snapshotComparison(signals, b, current)
	snapshotUS := time.Since(started).Microseconds()
	ctx, cancel := context.WithDeadline(t.ctx, started.Add(comparisonDeadline))
	finish := func(result ComparisonResult) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.trial != t || t.ctx.Err() != nil || t.results[source].Status != "pending" {
			return
		}
		if ctx.Err() != nil || time.Since(started) >= comparisonDeadline {
			result = ComparisonResult{Status: "timeout"}
		}
		result.ElapsedUS = time.Since(started).Microseconds()
		result.SnapshotUS = snapshotUS
		t.results[source] = result
	}
	stopTimer := context.AfterFunc(ctx, func() { finish(ComparisonResult{Status: "timeout"}) })
	go func() {
		defer cancel()
		defer stopTimer()
		defer func() {
			p.mu.Lock()
			p.workers--
			p.mu.Unlock()
		}()
		result := ComparisonResult{Status: "failed"}
		defer func() {
			if recover() != nil {
				result = ComparisonResult{Status: "failed"}
			}
			finish(result)
		}()
		if ctx.Err() == nil {
			result = worker(ctx, in)
		}
	}()
}

func compareRepeated(ctx context.Context, in comparisonInput) ComparisonResult {
	model := experimental.Fit(in.signals).WithRepeatedVeto()
	if ctx.Err() != nil {
		return ComparisonResult{Status: "timeout"}
	}
	proposals := model.Assess(in.candidates, in.options)
	result := ComparisonResult{Status: "compared", Candidates: len(in.current)}
	for _, next := range proposals {
		prior, ok := in.current[next.EvidenceKey]
		if !ok {
			return ComparisonResult{Status: "invalid"}
		}
		delete(in.current, next.EvidenceKey)
		if prior.Selected {
			result.Current++
		}
		if next.Decision.Selected {
			result.New++
		}
		if next.Decision.Selected && !prior.Selected {
			result.Added++
		}
		if prior.Selected && !next.Decision.Selected {
			result.Removed++
			switch prior.Reason {
			case domain.SelectionPreferencePromotion:
				result.LostPromotions++
			case domain.SelectionProtected:
				result.LostProtected++
			}
		}
	}
	if len(in.current) > 0 || result.New > in.options.Limit {
		return ComparisonResult{Status: "invalid"}
	}
	return result
}
