package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
)

func TestSemanticRouting(t *testing.T) {
	c := Criteria{Names: []string{"widget"}, Context: []string{"builder"}, Adjacent: []string{"assistant"}, Events: map[string]bool{"evt": true}}
	e := sample("one")
	i := domain.ReasonedItem{WhatChanged: "A new workflow ships"}
	e.Relation = "new_consequence"
	if c.Simulate(e, i, false) != Match {
		t.Fatal("semantic development without keywords lost")
	}
	e.Relation = "duplicate_report"
	if c.Simulate(e, i, false) != Skip {
		t.Fatal("repeat")
	}
	e.Uncertain = true
	e.Tags = nil
	if c.Simulate(e, i, false) != Review {
		t.Fatal("incomplete")
	}
	e.Tags = []string{"builder", "widget"}
	if c.Simulate(e, i, true) != Match {
		t.Fatal("strong")
	}
	e.Tags = []string{"assistant"}
	if c.Simulate(e, i, false) != Review {
		t.Fatal("ambiguous")
	}
	e.Tags = []string{"golf"}
	if c.Simulate(e, i, false) != Skip || c.Simulate(e, i, true) != Review {
		t.Fatal("negative")
	}
}
