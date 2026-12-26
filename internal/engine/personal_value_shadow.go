package engine

import (
	"slices"
	"sync"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
)

// A separate opt-in enables a bounded aggregate trial. No worker gets a store, provider,
// publisher, fitted New profile or native post content.
type ValuePreview struct {
	Passive                                                            *ValueSeries `json:",omitempty"`
	Protected, Urgent, LostUrgent                                      int
	Status                                                             string
	Expires                                                            time.Time
	Source                                                             domain.Source
	Candidates, Excluded, New, Personal, Added, Removed, LostProtected int
	NewTopics, PersonalTopics                                          int
	SnapshotUS, ElapsedUS                                              int64
	Examples                                                           []ValueExample
}
type ValueExample struct {
	Position       int
	New, Personal  bool
	BaselineReason domain.SelectionReason
	Reason         string
}
type valueTrial struct {
	series *valueAccumulator
	report ValuePreview
	timer  *time.Timer
}
type valueShadow struct {
	mu    sync.Mutex
	trial *valueTrial
	busy  bool
}

func (e *Engine) StartValuePreview() bool {
	return e.startValuePreview(false)
}

func (e *Engine) StartPassiveValuePreview() bool {
	return e.startValuePreview(true)
}

func (e *Engine) startValuePreview(passive bool) bool {
	s := &e.valueShadow
	s.mu.Lock()
	defer s.mu.Unlock()
	if !e.config.Dev || s.busy || s.trial != nil {
		return false
	}
	retention := comparisonRetention
	if passive {
		retention = 24 * time.Hour
	}
	t := &valueTrial{report: ValuePreview{Status: "waiting", Expires: time.Now().Add(retention)}}
	if passive {
		t.series = newValueAccumulator()
	}
	s.trial = t
	t.timer = time.AfterFunc(retention, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.trial == t {
			s.trial = nil
		}
	})
	return true
}
func (e *Engine) ClearValuePreview() {
	s := &e.valueShadow
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trial != nil {
		s.trial.timer.Stop()
		s.trial = nil
	}
}
func (e *Engine) ValuePreview() ValuePreview {
	s := &e.valueShadow
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trial == nil || !time.Now().Before(s.trial.report.Expires) {
		return ValuePreview{Status: "off"}
	}
	r := s.trial.report
	if s.trial.series != nil {
		r.Passive = s.trial.series.snapshot()
	}
	r.Examples = slices.Clone(r.Examples)
	return r
}
func (s *valueShadow) waiting(at time.Time) *valueTrial {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.trial; t != nil && (t.report.Status == "waiting" || t.series != nil && t.report.Status == "comparing") && at.Before(t.report.Expires) {
		return t
	}
	return nil
}

type valueSnapshot struct {
	at       time.Time
	source   domain.Source
	rules    domain.ReaderRules
	limit    int
	pool     []pv.Candidate
	baseline map[string]domain.SelectionDecision
}

func (s *valueShadow) observe(t *valueTrial, source domain.Source, at time.Time, rules domain.ReaderRules, b recommendation.Batch, scored []domain.ScoredAssessment) {
	start := time.Now()
	s.mu.Lock()
	if t == nil || s.trial != t || !start.Before(t.report.Expires) {
		s.mu.Unlock()
		return
	}
	if s.busy || t.report.Status != "waiting" {
		if t.series != nil && s.busy {
			t.series.counts.Busy++
		}
		s.mu.Unlock()
		return
	}
	t.report.Source = source
	if len(b.Candidates) == 0 && len(scored) == 0 {
		t.finish(ValuePreview{Status: "empty", Source: source, Expires: t.report.Expires})
		s.mu.Unlock()
		return
	}
	if len(b.Candidates) > 256 || len(b.Candidates) != len(scored) || b.Options.Limit < 1 || b.Options.Limit > 15 {
		t.finish(ValuePreview{Status: "incomplete", Source: source, Expires: t.report.Expires})
		s.mu.Unlock()
		return
	}
	s.busy = true
	t.report.Status = "comparing"
	report := ValuePreview{Source: source, Expires: t.report.Expires}
	s.mu.Unlock()

	in := valueSnapshot{at: at, source: source, limit: b.Options.Limit, baseline: map[string]domain.SelectionDecision{}}
	for _, r := range rules.ForRanking(source, at) {
		r.Until = nil
		in.rules.Rules = append(in.rules.Rules, r)
	}
	for _, v := range scored {
		if v.Decision != nil {
			in.baseline[v.Assessment.EvidenceKey] = *v.Decision
		}
	}
	for _, c := range b.Candidates {
		k := c.EvidenceKey
		c.Rationale = ""
		c.KnowledgeRelation = ""
		c.ContentType = ""
		c.TopicTags = slices.Clone(c.TopicTags)
		c.TopicFacets = nil
		in.pool = append(in.pool, pv.Candidate{CandidateAssessment: c, Source: source, Unavailable: b.Options.ExcludedEvidence[k], MaterialChange: b.Options.ProtectedEvidence[k]})
	}
	report.SnapshotUS = time.Since(start).Microseconds()
	go func() {
		defer func() {
			if recover() != nil {
				report.Status = "incomplete"
			}
			elapsed := time.Since(start)
			if elapsed > comparisonDeadline {
				report.Status = "timeout"
			}
			if report.Status != "ready" {
				report = ValuePreview{Status: report.Status, Source: source, Expires: report.Expires, SnapshotUS: report.SnapshotUS}
			}
			report.ElapsedUS = elapsed.Microseconds()
			s.mu.Lock()
			defer s.mu.Unlock()
			s.busy = false
			if s.trial == t {
				t.finish(report)
			}
		}()
		compareValue(in, &report)
	}()
}

func compareValue(in valueSnapshot, r *ValuePreview) {
	r.Status = "incomplete"
	if len(in.baseline) != len(in.pool) {
		return
	}
	seen := map[string]bool{}
	for _, c := range in.pool {
		key := c.EvidenceKey
		d, ok := in.baseline[key]
		if !ok || key == "" || seen[key] || d.PolicyVersion != domain.RecommendationNew || c.Unavailable && d.Selected {
			return
		}
		seen[key] = true
	}
	// G1 intentionally measures cold start. No assumed goals or discovery labels.
	policy := pv.Policy{Profile: pv.Fresh(in.at), Rules: in.rules}
	page := policy.Compose(in.pool, nil, nil, in.limit, in.limit, in.at)
	picks := map[string]bool{}
	for _, p := range page.Picks {
		picks[p.Item] = true
	}
	newTopics, personalTopics := map[string]bool{}, map[string]bool{}
	var same []ValueExample
	r.Candidates = len(in.pool)
	for i, c := range in.pool {
		key := c.EvidenceKey
		d := in.baseline[key]
		selected := picks[key]
		if c.Unavailable {
			r.Excluded++
			continue
		}
		if d.Selected {
			r.New++
			if d.Reason == domain.SelectionProtected {
				r.Protected++
				if c.Urgency >= .85 {
					r.Urgent++
					if !selected {
						r.LostUrgent++
					}
				}
			}
		}
		if selected {
			r.Personal++
		}
		if selected && !d.Selected {
			r.Added++
		}
		if d.Selected && !selected {
			r.Removed++
			if d.Reason == domain.SelectionProtected {
				r.LostProtected++
			}
		}
		for _, tag := range c.TopicTags {
			k := domain.TopicKey(tag)
			if k == "" {
				continue
			}
			if d.Selected {
				newTopics[k] = true
			}
			if selected {
				personalTopics[k] = true
			}
		}
		example := ValueExample{i + 1, d.Selected, selected, d.Reason, page.Decisions[i].Reason}
		if selected != d.Selected {
			r.Examples = append(r.Examples, example)
		} else if len(same) < 3 {
			same = append(same, example)
		}
	}
	r.NewTopics = len(newTopics)
	r.PersonalTopics = len(personalTopics)
	r.Examples = append(r.Examples, same...)
	r.Examples = r.Examples[:min(len(r.Examples), 3):min(len(r.Examples), 3)]
	r.Status = "ready"
}
