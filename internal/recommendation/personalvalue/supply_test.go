package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"testing"
)

func TestSupply(t *testing.T) {
	a := Supply{Source: "x", PlannedMS: 100, UnusedMS: 80}
	b := Supply{Source: "linkedin", Captured: 3, Eligible: 2, Selected: 1, PlannedMS: capturebudget.BrowserMS - 10}
	if d := SuggestTransfer(a, b); d.BrowserMS != 10 || a.PlannedMS != 100 {
		t.Fatal(d)
	}
	a.Failed = true
	if a.Gap() != "capture failure" || SuggestTransfer(a, b).BrowserMS != 0 {
		t.Fatal("failure")
	}
	a.Failed = false
	a.Captured = 3
	a.Eligible = 1
	if a.Gap() != "ranking loss" || SuggestTransfer(a, b).BrowserMS != 0 {
		t.Fatal("rank")
	}
}
