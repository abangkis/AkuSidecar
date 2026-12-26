package engine

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"maps"
	"slices"
)

const valueTarget = 30

type ValueCounts struct {
	Pairs, Candidates, Excluded, New, Personal, Added, Removed int
	Protected, LostProtected, Urgent, LostUrgent               int
	NewTopics, PersonalTopics                                  int
}

func (c *ValueCounts) add(r ValuePreview) {
	c.Pairs++
	c.Candidates += r.Candidates
	c.Excluded += r.Excluded
	c.New += r.New
	c.Personal += r.Personal
	c.Added += r.Added
	c.Removed += r.Removed
	c.Protected += r.Protected
	c.LostProtected += r.LostProtected
	c.Urgent += r.Urgent
	c.LostUrgent += r.LostUrgent
	c.NewTopics += r.NewTopics
	c.PersonalTopics += r.PersonalTopics
}

type ValueSeries struct {
	ValueCounts
	Target, Empty, Incomplete, Timeout, Busy int
	SnapshotP95US, ElapsedP95US              int64
	Sources                                  map[domain.Source]ValueCounts
}
type valueAccumulator struct {
	counts                      ValueSeries
	snapshotTimes, elapsedTimes []int64
}

func newValueAccumulator() *valueAccumulator {
	return &valueAccumulator{counts: ValueSeries{Target: valueTarget, Sources: map[domain.Source]ValueCounts{}}}
}
func percentile95(v []int64) int64 {
	if len(v) == 0 {
		return 0
	}
	copy := slices.Clone(v)
	slices.Sort(copy)
	return copy[(95*len(copy)-1)/100]
}
func (a *valueAccumulator) snapshot() *ValueSeries {
	r := a.counts
	r.Sources = maps.Clone(r.Sources)
	r.SnapshotP95US = percentile95(a.snapshotTimes)
	r.ElapsedP95US = percentile95(a.elapsedTimes)
	return &r
}

// Called under valueShadow.mu. Passive trials retain no individual examples,
// input positions, evidence identifiers or activity history between runs.
func (t *valueTrial) finish(r ValuePreview) {
	a := t.series
	if a == nil {
		t.report = r
		return
	}
	if a.counts.Pairs >= valueTarget {
		return
	}
	switch r.Status {
	case "ready":
		if r.Candidates <= r.Excluded {
			a.counts.Empty++
			break
		}
		a.counts.ValueCounts.add(r)
		source := a.counts.Sources[r.Source]
		source.add(r)
		a.counts.Sources[r.Source] = source
		a.snapshotTimes = append(a.snapshotTimes, r.SnapshotUS)
		a.elapsedTimes = append(a.elapsedTimes, r.ElapsedUS)
	case "empty":
		a.counts.Empty++
	case "timeout":
		a.counts.Timeout++
	default:
		a.counts.Incomplete++
	}
	t.report = ValuePreview{Status: "waiting", Expires: r.Expires}
	if a.counts.Pairs >= valueTarget {
		t.report.Status = "finished"
	}
}
