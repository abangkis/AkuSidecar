package engine

import (
	"context"
	"encoding/json"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"reflect"
	"strings"
	"testing"
)

func TestCaptureBudgetShadowPrepared(t *testing.T) {
	ctx := context.Background()
	e, s := singleSourceEngine(t, reasoning.Deterministic{})
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateEnabled = true
	if err = s.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	x, err := e.StartPreparedUpdateNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if x.Coverage["captureBudgetStart"] == nil {
		t.Fatal("no admission snapshot")
	}
	const key = "x:000000000000000000000124"
	completeActiveRun(t, e, s, x.ID, domain.SourceX, key)
	done := waitSession(t, e, x.ID, func(v domain.Session) bool { return v.Coverage["captureBudgetShadow"] != nil })
	raw, err := json.Marshal(done.Coverage["captureBudgetShadow"])
	if err != nil {
		t.Fatal(err)
	}
	var r capturebudget.Receipt
	if err = json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	if r.Keys != 1 || len(r.Profiles) != 2 || r.TokenLimit == 0 || len(r.Profiles[0].Decisions) != 1 || strings.Contains(string(raw), key) || done.Status != "completed" || len(done.Items) != 1 {
		t.Fatalf("%s %s items=%d", raw, done.Status, len(done.Items))
	}
	if err = s.RecordCaptureBudgetShadow(ctx, x.ID); err != nil {
		t.Fatal(err)
	}
	fresh, err := s.GetSession(ctx, x.ID)
	if err != nil || !reflect.DeepEqual(fresh.Coverage, done.Coverage) {
		t.Fatal("receipt changed on retry", err)
	}
}

func TestCaptureBudgetShadowCancelAndVisible(t *testing.T) {
	ctx := context.Background()
	e, s := singleSourceEngine(t, reasoning.Deterministic{})
	x, err := e.startSession(ctx, "shadow fixture", domain.UpdatePolicy{Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic, CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 100000, AutomaticLeft: 0}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := e.ClaimCommand(ctx, x.Runs[0].ID, "fixture")
	if err != nil || c == nil {
		t.Fatal("shadow vetoed a real claim", err)
	}
	if err = e.CancelSession(ctx, x.ID); err != nil {
		t.Fatal(err)
	}
	done, err := s.GetSession(ctx, x.ID)
	if err != nil || done.Status != "cancelled" || done.Coverage["captureBudgetShadow"] == nil {
		t.Fatalf("cancel: %v %+v", err, done.Coverage)
	}
	e2, s2 := singleSourceEngine(t, reasoning.Deterministic{})
	v, err := e2.StartVisibleUpdate(ctx, "visible fixture")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, e2, s2, v.ID, domain.SourceX, "x:000000000000000000000126")
	end := waitSession(t, e2, v.ID, func(v domain.Session) bool { return v.Status == "completed" })
	if end.Coverage["captureBudgetShadow"] != nil || end.Coverage["captureBudgetStart"] != nil {
		t.Fatal("visible session changed")
	}
}
