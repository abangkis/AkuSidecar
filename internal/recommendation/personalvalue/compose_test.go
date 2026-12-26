package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
	"github.com/abangkis/AkuSidecar/internal/selection"
	"testing"
)

func TestBalance(t *testing.T) {
	pool := []Candidate{sample("ai", "x", "ai"), sample("space", "x", "space")}
	pool[0].Materiality = 1
	r := experimental.Fit(nil).WithRepeatedVeto().Assess([]domain.CandidateAssessment{pool[0].CandidateAssessment, pool[1].CandidateAssessment}, selection.Options{Limit: 1, Mode: "guarded_live"})
	if !r[0].Decision.Selected || r[0].EvidenceKey != "ai" {
		t.Fatal(r)
	}
	recent := []Slot{{"1", "ai", "interest"}, {"2", "ai", "interest"}, {"3", "ai", "interest"}}
	p := Policy{}
	lane := map[string]string{"space": "wide"}
	page := p.Compose(pool, recent, lane, 4, 1, now)
	if len(page.Picks) != 1 || page.Picks[0].Item != "ai" {
		t.Fatal("material update displaced", page)
	}
	// Below the protection threshold the exploration slot is available again.
	pool[0].Materiality = .84
	page = p.Compose(pool, recent, lane, 4, 1, now)
	if len(page.Picks) != 1 || page.Picks[0].Item != "space" {
		t.Fatal(page)
	}
	pool[1].EvidenceStrength = .1
	page = p.Compose(pool, recent, lane, 1, 1, now)
	if !page.DiscoveryShortfall || page.Picks[0].Item != "ai" {
		t.Fatal(page)
	}
}
