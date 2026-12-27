package engine

import (
	"context"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
)

// Serialize the durable next choice with session creation. A running batch
// finishes or is explicitly cancelled before admission can use the choice.
func (e *Engine) SetNextRecommendation(ctx context.Context, version string) error {
	e.operation.lockFor("SetNextRecommendation")
	defer e.operation.Unlock()
	if !e.store.CanRecommend(version) {
		return errors.New("recommendation unavailable")
	}
	if err := e.store.RequireHealthyDatabase(ctx); err != nil {
		return err
	}
	if version == domain.RecommendationPersonalValue {
		if _, err := e.personalValueProfile(ctx); err != nil {
			return err
		}
	} else if version == domain.RecommendationNew {
		if experimental.RepeatedVersion != version {
			return errors.New("New is unavailable")
		}
		// New has no saved model. Exercise the installed module without
		// synchronizing the feedback ledger or touching any external service.
		if _, err := e.assessBounded(ctx, repeatedPolicy{}, recommendation.Batch{}); err != nil {
			return err
		}
	}
	return e.store.SetNextRecommendation(ctx, version)
}

func (e *Engine) SaveReaderRules(ctx context.Context, p domain.ReaderRules) (domain.ReaderRules, error) {
	e.operation.lockFor("SaveReaderRules")
	defer e.operation.Unlock()
	e.readerRulesMu.Lock()
	defer e.readerRulesMu.Unlock()
	if err := e.store.RequireHealthyDatabase(ctx); err != nil {
		return domain.ReaderRules{}, err
	}
	return e.store.SaveReaderRules(ctx, p)
}

type repeatedPolicy struct {
	signals []preference.Signal
	rules   map[string]domain.ReaderRule
}

func (p repeatedPolicy) AssessBatch(b recommendation.Batch) []recommendation.Proposal {
	return experimental.Fit(p.signals).WithRepeatedVeto().AssessLocal(b.Candidates, b.Options, p.rules)
}

type assessmentPolicy interface {
	AssessBatch(recommendation.Batch) []recommendation.Proposal
}

// Share the passive worker ceiling. Late results have no path to publication.
func (e *Engine) assessBounded(parent context.Context, policy assessmentPolicy, b recommendation.Batch) ([]domain.ScoredAssessment, error) {
	p := &e.comparison
	p.mu.Lock()
	if p.workers >= 2 {
		p.mu.Unlock()
		return nil, errors.New("Recommendation engine is busy. Try again later.")
	}
	p.workers++
	p.mu.Unlock()
	deadline := time.Now().Add(comparisonDeadline)
	ctx, cancel := context.WithDeadline(parent, deadline)
	defer cancel()
	type result struct {
		scores []domain.ScoredAssessment
		err    error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			if recover() != nil {
				r = result{err: errors.New("Recommendation evaluation failed")}
			}
			p.mu.Lock()
			p.workers--
			p.mu.Unlock()
			done <- r
		}()
		r.scores, r.err = assessBatch(ctx, policy, b)
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-done:
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, context.DeadlineExceeded
		}
		return r.scores, r.err
	}
}
