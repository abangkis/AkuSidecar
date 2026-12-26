package personalvalue

import (
	"slices"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// ReplayRow contains stable identities only. The model's eventKey may be a
// position alias reused across runs and is never a global duplicate key.
type ReplayRow struct {
	Candidate
	Fingerprint, EventID string
	Observed             time.Time
	FirstSeen            time.Time
}

type IndependentReport struct {
	Rated, Duplicates, Unverified, UnmatchedFeedback int
	Historical, Later                                Cohort
	HistoricalOffsets                                []WindowCheck
}

type WindowCheck struct {
	FirstWindow, Picks, ExactReplacements, ExtraReplacements, LostProtected int
}

const replayWindow = 12

type Cohort struct {
	Candidates, Eligible, Windows, Competitive int
	ExactEffects, AdditionalLinks              int
	BySource                                   map[domain.Source]int
	Baseline, Exact, Extended                  SelectionCounts
	ExactChanges, ExtraChanges, TotalChanges   SelectionChanges
}

type SelectionCounts struct {
	Picks, Topics, Sources, Untagged, Protected int
}

type SelectionChanges struct {
	Added, Removed, LostProtected int
}

// CompareIndependent holds the authorized feedback snapshot fixed. Each group
// contributes its earliest candidate, or none if any member was rated. Split
// before windowing so historical examples cannot fill a later sample.
func (p Policy) CompareIndependent(rows []ReplayRow, at time.Time) IndependentReport {
	var report IndependentReport
	groups := replayGroups(rows)
	byItem := map[Aspect]int{}
	for i, r := range rows {
		if r.EvidenceKey != "" {
			byItem[Aspect{r.EvidenceKey, r.Source}] = groups[i]
		}
	}
	var cutoff time.Time
	rated := map[Aspect]bool{}
	touched := map[int]bool{}
	feedback := []Event{}
	// Expired judgments still identify rated posts, but cannot affect scoring.
	for _, e := range p.Profile.accessible(p.Access, at, true) {
		if e.Kind != "feedback" {
			continue
		}
		if e.At.After(cutoff) {
			cutoff = e.At
		}
		k := Aspect{e.Item, e.Source}
		group, ok := byItem[k]
		if !ok {
			report.UnmatchedFeedback++
			continue
		}
		rated[k] = true
		touched[group] = true
		feedback = append(feedback, e)
	}
	p.Profile.Events = feedback
	order := make([]int, len(rows))
	for i := range rows {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return rows[a].Observed.Compare(rows[b].Observed) })
	var historical, later []Candidate
	seen := map[int]bool{}
	for _, i := range order {
		r, g := rows[i], groups[i]
		switch {
		case rated[Aspect{r.EvidenceKey, r.Source}]:
			report.Rated++
		case touched[g] || seen[g]:
			report.Duplicates++
		case r.EvidenceKey == "" || r.Source == "" || r.Observed.IsZero() || r.Observed.After(at) || r.Fingerprint == "" && r.EventID == "":
			report.Unverified++
		default:
			seen[g] = true
			if !cutoff.IsZero() && r.Observed.After(cutoff) && r.FirstSeen.After(cutoff) && !r.FirstSeen.After(at) {
				later = append(later, r.Candidate)
			} else {
				historical = append(historical, r.Candidate)
			}
		}
	}
	report.Historical = p.compareWindows(historical, at, replayWindow)
	report.Later = p.compareWindows(later, at, replayWindow)
	// Move boundaries without dropping candidates or joining the oldest
	// posts to the newest. Never pool these repeats as independent samples.
	if len(historical) >= replayWindow {
		for first := 1; first < replayWindow; first++ {
			c := p.compareWindows(historical, at, first)
			report.HistoricalOffsets = append(report.HistoricalOffsets, WindowCheck{
				FirstWindow: first, Picks: c.Baseline.Picks, ExactReplacements: c.ExactChanges.Added,
				ExtraReplacements: c.ExtraChanges.Added, LostProtected: c.TotalChanges.LostProtected,
			})
		}
	}
	return report
}

// Join identity chains before splitting. A repeat can share its event with one
// row and its content fingerprint with another, including a later rated row.
func replayGroups(rows []ReplayRow) []int {
	parents := make([]int, len(rows))
	root := func(i int) int {
		for parents[i] != i {
			parents[i] = parents[parents[i]]
			i = parents[i]
		}
		return i
	}
	first := map[[2]string]int{}
	for i, r := range rows {
		parents[i] = i
		for _, key := range [][2]string{{"post", r.EvidenceKey}, {"content", r.Fingerprint}, {"event", r.EventID}} {
			if key[1] == "" {
				continue
			}
			if j, ok := first[key]; ok {
				parents[root(i)] = root(j)
			} else {
				first[key] = i
			}
		}
	}
	for i := range parents {
		parents[i] = root(i)
	}
	return parents
}

// All three arms see the same 12-post windows, three slots, ordering, reader
// controls and clock. Counts measure exposure, never inferred reader utility.
func (p Policy) compareWindows(pool []Candidate, at time.Time, first int) Cohort {
	const slots = 3
	stats := Cohort{Candidates: len(pool), BySource: map[domain.Source]int{}}
	base := p
	base.Profile.Events = nil
	for len(pool) > 0 {
		n := min(first, len(pool))
		window := pool[:n]
		pool = pool[n:]
		first = replayWindow
		stats.Windows++
		cold := base.Compose(window, nil, nil, slots, slots, at)
		pair := p.CompareTopics(window, slots, at)
		eligible := 0
		for i, c := range window {
			stats.BySource[c.Source]++
			if cold.Decisions[i].Eligible {
				eligible++
			}
			if cold.Decisions[i].Score != pair.Exact.Decisions[i].Score {
				stats.ExactEffects++
			}
		}
		stats.Eligible += eligible
		if eligible > slots {
			stats.Competitive++
		}
		stats.AdditionalLinks += len(pair.Links)
		original := stats.Baseline.add(window, cold)
		exact := stats.Exact.add(window, pair.Exact)
		extended := stats.Extended.add(window, pair.Extended)
		stats.ExactChanges.add(original, exact)
		stats.ExtraChanges.add(exact, extended)
		stats.TotalChanges.add(original, extended)
	}
	return stats
}

// Count distinct topics and platforms per window, then sum over windows.
func (s *SelectionCounts) add(pool []Candidate, page Page) map[string]bool {
	topics := map[string]bool{}
	sources := map[domain.Source]bool{}
	selected := map[string]bool{}
	for _, pick := range page.Picks {
		selected[pick.Item] = false
	}
	for i, c := range pool {
		if _, ok := selected[c.EvidenceKey]; !ok {
			continue
		}
		s.Picks++
		sources[c.Source] = true
		if page.Decisions[i].Protected {
			selected[c.EvidenceKey] = true
			s.Protected++
		}
		tagged := false
		for _, tag := range c.TopicTags {
			if k := domain.TopicKey(tag); k != "" {
				topics[k] = true
				tagged = true
			}
		}
		if !tagged {
			s.Untagged++
		}
	}
	s.Topics += len(topics)
	s.Sources += len(sources)
	return selected
}

func (s *SelectionChanges) add(before, after map[string]bool) {
	for id, protected := range before {
		if _, ok := after[id]; !ok {
			s.Removed++
			if protected {
				s.LostProtected++
			}
		}
	}
	for id := range after {
		if _, ok := before[id]; !ok {
			s.Added++
		}
	}
}
