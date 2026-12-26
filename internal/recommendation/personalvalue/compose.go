package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"time"
)

type Slot struct{ Item, Topic, Lane string }
type Page struct {
	Picks              []Slot
	Decisions          []Decision
	DiscoveryShortfall bool
}

// Keep protection separate from the score so an exploration bonus or a
// pile of learned negatives cannot displace a protected item at capacity.
func prefer(first, protected, incumbent bool, score, best float64) bool {
	if first || protected != incumbent {
		return first || protected
	}
	return score > best
}

// Compose consumes a bounded window of recent admissions supplied by the host.
// Explore only when eligible alternatives exist. Charge each pick to one lane.
func (p Policy) Compose(pool []Candidate, recent []Slot, discovery map[string]string, limit, capacity int, at time.Time) Page {
	return compose(pool, p.Evaluate(pool, at), recent, discovery, limit, capacity)
}

func compose(pool []Candidate, decisions []Decision, recent []Slot, discovery map[string]string, limit, capacity int) Page {
	result := Page{Decisions: decisions}
	counts := map[string]int{}
	topics := map[string]int{}
	seen := map[string]bool{}
	add := func(s Slot) { counts[s.Lane]++; topics[s.Topic]++; seen[s.Item] = true }
	for _, s := range recent {
		add(s)
	}
	target := map[string]float64{"interest": .5, "goal": .25, "adjacent": .15, "wide": .1}
	for len(result.Picks) < min(limit, capacity) {
		n := len(recent) + len(result.Picks) + 1
		due := n >= 4 && (counts["wide"]+counts["adjacent"])*4 < n
		best, score := -1, -1e9
		var pick Slot
		found := false
		for i, d := range result.Decisions {
			if !d.Eligible || seen[d.Item] {
				continue
			}
			c := pool[i]
			lane := "interest"
			if d.Goal {
				lane = "goal"
			} else if x := discovery[d.Item]; x == "adjacent" || x == "wide" {
				lane = x
			}
			topic := ""
			if len(c.TopicTags) > 0 {
				topic = domain.TopicKey(c.TopicTags[0])
			}
			v := d.Score + .08*(target[lane]-float64(counts[lane])/float64(n)) - .06*float64(min(3, topics[topic]))
			if !d.Protected && (lane == "adjacent" || lane == "wide") {
				found = true
				if due {
					v += 2
				}
			}
			if prefer(best < 0, d.Protected, best >= 0 && result.Decisions[best].Protected, v, score) {
				best, score = i, v
				pick = Slot{d.Item, topic, lane}
			}
		}
		if due && !found {
			result.DiscoveryShortfall = true
		}
		if best < 0 {
			break
		}
		result.Picks = append(result.Picks, pick)
		add(pick)
	}
	for i, d := range result.Decisions {
		if d.Eligible && !seen[d.Item] {
			result.Decisions[i].Reason = "capacity"
		}
	}
	return result
}
