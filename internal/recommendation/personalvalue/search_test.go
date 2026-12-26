package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func TestSearchReview(t *testing.T) {
	for _, tc := range []string{"declined", "changed", "denied", "expired", "approved"} {
		r := ReviewSearch("startup funding", domain.SourceX, now.Add(time.Minute))
		shown := r.Preview()
		if shown.Query != "startup funding" || shown.Destination != domain.SourceX || shown.Disclosure == "" {
			t.Fatal("preview")
		}
		at := now
		if tc == "changed" {
			shown.Query = "private"
		}
		if tc == "expired" {
			at = now.Add(time.Hour)
		}
		v, ok := r.Decide(shown, tc != "declined", tc != "denied", at)
		if ok != (tc == "approved") || !ok && v.Query != "" {
			t.Fatal(tc)
		}
		if _, ok = r.Decide(r.Preview(), true, true, now); ok {
			t.Fatal("replay")
		}
	}
	if ReviewSearch("private", "unknown", now) != nil {
		t.Fatal("destination")
	}
}
