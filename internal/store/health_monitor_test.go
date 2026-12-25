package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestCollectionHealthReuseAndExpiry(t *testing.T) {
	ctx := context.Background()
	clock := &mutableStoreClock{now: time.Now()}
	s := openTestStoreWithClock(t, clock)
	s.health.readerDSN = s.dsn + "&mode=ro"
	first, err := s.RecentDatabaseHealth(ctx)
	if err != nil || first.Status != "healthy" || first.EffectiveDatabaseBytes <= 0 {
		t.Fatal(first, err)
	}
	clock.now = clock.now.Add(time.Minute)
	if _, err = s.db.Exec("UPDATE meta SET value=value WHERE key='schema_version'"); err != nil {
		t.Fatal(err)
	}
	before := s.health.checked
	if err = s.RequireCollectionHealth(ctx); err != nil || s.health.checked != before {
		t.Fatal("warm check", err)
	}
	clock.now = before.Add(healthMaxAge)
	if err = s.RequireCollectionHealth(ctx); err != nil || s.health.checked != clock.now {
		t.Fatal("expired", err)
	}
	clock.now = before
	if err = s.RequireCollectionHealth(ctx); err != nil || s.health.checked != before {
		t.Fatal("clock rollback", err)
	}
	s.ObserveDatabaseError(ErrDatabaseMaintenanceRequired)
	s.health.readerDSN = "file:missing-monitor-fixture.db?mode=ro"
	if err = s.RequireCollectionHealth(ctx); err == nil || !s.health.checked.IsZero() {
		t.Fatal("reused failed scan")
	}
	s.health.readerDSN = s.dsn + "&mode=ro"
	if err = s.RequireCollectionHealth(ctx); err != nil {
		t.Fatal("recovery", err)
	}
}

func TestCollectionHealthExternalChange(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	s.health.readerDSN = s.dsn + "&mode=ro"
	if err := s.RequireCollectionHealth(ctx); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", s.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	other.SetMaxOpenConns(1)
	if _, err = other.Exec("PRAGMA foreign_keys=OFF"); err != nil {
		t.Fatal(err)
	}
	if _, err = other.Exec("INSERT INTO auto_update_batches(session_id,state,created_at) VALUES('missing','preparing','now')"); err != nil {
		t.Fatal(err)
	}
	if err = s.RequireCollectionHealth(ctx); !errors.Is(err, ErrDatabaseMaintenanceRequired) {
		t.Fatalf("unexpected admission %v", err)
	}
	if _, err = other.Exec("DELETE FROM auto_update_batches WHERE session_id='missing'"); err != nil {
		t.Fatal(err)
	}
	if err = s.RequireCollectionHealth(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("PRAGMA foreign_keys=OFF"); err != nil {
		t.Fatal(err)
	}
	if err = s.RequireCollectionHealth(ctx); !errors.Is(err, ErrDatabaseMaintenanceRequired) {
		t.Fatal(err)
	}
}

func TestCollectionHealthPeriodic(t *testing.T) {
	s := openTestStore(t)
	stop := s.startHealthMonitor(25 * time.Millisecond)
	defer stop()
	wait := func(after time.Time) time.Time {
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			s.health.mu.Lock()
			checked := s.health.checked
			s.health.mu.Unlock()
			if checked.After(after) {
				return checked
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("monitor did not refresh")
		return time.Time{}
	}
	wait(wait(time.Time{}))
}

func BenchmarkCollectionHealth(b *testing.B) {
	s, err := Open(filepath.Join(b.TempDir(), "health.db"), domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true))
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.Exec("CREATE TABLE fixture(payload BLOB); INSERT INTO fixture VALUES(zeroblob(33554432))"); err != nil {
		b.Fatal(err)
	}
	s.health.readerDSN = s.dsn + "&mode=ro"
	ctx := context.Background()
	b.Run("full", func(b *testing.B) {
		for b.Loop() {
			if err := s.RequireHealthyDatabase(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})
	if err = s.RequireCollectionHealth(ctx); err != nil {
		b.Fatal(err)
	}
	b.Run("warm", func(b *testing.B) {
		for b.Loop() {
			if err := s.RequireCollectionHealth(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})
}
