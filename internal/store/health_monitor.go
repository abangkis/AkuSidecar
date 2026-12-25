package store

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	sqlite3 "modernc.org/sqlite/lib"
)

const (
	healthInterval = 5 * time.Minute
	healthMaxAge   = 6 * time.Minute
)

// Only the running app opts in. Maintenance, backup and retention always use
// fresh checks on their own connection or transaction.
type healthMonitor struct {
	mu         sync.Mutex
	readerDSN  string
	running    chan struct{}
	generation uint64
	checked    time.Time
	version    int64
	result     DatabaseHealth
}

func (s *Store) invalidateHealth() {
	m := &s.health
	m.mu.Lock()
	m.generation++
	m.checked = time.Time{}
	m.mu.Unlock()
}

// ObserveDatabaseError invalidates a previous pass on SQLite I/O, corruption,
// invalid database or foreign key errors. Recheck before the next admission.
func (s *Store) ObserveDatabaseError(err error) {
	if err == nil {
		return
	}
	var code interface{ Code() int }
	if errors.Is(err, ErrDatabaseMaintenanceRequired) || (errors.As(err, &code) &&
		(code.Code()&255 == sqlite3.SQLITE_IOERR || code.Code()&255 == sqlite3.SQLITE_CORRUPT || code.Code()&255 == sqlite3.SQLITE_NOTADB || code.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY)) {
		s.invalidateHealth()
	}
}

// StartHealthMonitor is called once before serving HTTP. Stop it before closing
// the store. Scans use a separate read-only WAL snapshot, never the write pool.
func (s *Store) StartHealthMonitor() func() {
	return s.startHealthMonitor(healthInterval)
}

func (s *Store) startHealthMonitor(interval time.Duration) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.health.readerDSN = s.dsn + "&mode=ro"
	go func() {
		defer close(done)
		tick := time.NewTicker(interval)
		defer tick.Stop()
		for {
			_, err := s.integrity(ctx, true)
			if err != nil && ctx.Err() == nil && s.diagnosticLogger != nil {
				s.diagnosticLogger.Print("Background database health check failed. A fresh check is required before collection.")
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
	return func() { cancel(); <-done }
}

// data_version changes on commits by other connections. Normal writes through
// the single application connection do not turn every refill into a full scan.
func (s *Store) healthVersion(ctx context.Context) (int64, error) {
	var version int64
	err := s.db.QueryRowContext(ctx, "PRAGMA data_version").Scan(&version)
	if err == nil {
		err = requireForeignKeys(ctx, s.db)
	}
	if err != nil && ctx.Err() == nil {
		s.invalidateHealth()
	}
	return version, err
}

func (s *Store) integrity(ctx context.Context, force bool) (DatabaseHealth, error) {
	m := &s.health
	for {
		version, err := s.healthVersion(ctx)
		if err != nil {
			return DatabaseHealth{}, err
		}
		m.mu.Lock()
		age := s.Now().Sub(m.checked)
		if !force && !m.checked.IsZero() && age >= 0 && age < healthMaxAge && m.version == version {
			h := m.result
			m.mu.Unlock()
			return h, nil
		}
		if wait := m.running; wait != nil {
			m.mu.Unlock()
			select {
			case <-ctx.Done():
				return DatabaseHealth{}, ctx.Err()
			case <-wait:
				force = false
				continue
			}
		}
		gen := m.generation
		m.running = make(chan struct{})
		started := s.Now()
		m.mu.Unlock()

		h, err := s.scanIntegrity(ctx)
		if err == nil {
			var after int64
			after, err = s.healthVersion(ctx)
			if err == nil && after != version {
				err = ErrDatabaseHealthChanged
			}
		}
		m.mu.Lock()
		elapsed := s.Now().Sub(started)
		if err == nil && (m.generation != gen || elapsed < 0 || elapsed >= healthMaxAge) {
			err = ErrDatabaseHealthChanged
		}
		m.checked = time.Time{}
		if err == nil {
			m.checked, m.result, m.version = started, h, version
		}
		close(m.running)
		m.running = nil
		m.mu.Unlock()
		return h, err
	}
}

func (s *Store) scanIntegrity(ctx context.Context) (DatabaseHealth, error) {
	reader, err := sql.Open("sqlite", s.health.readerDSN)
	if err != nil {
		return DatabaseHealth{}, err
	}
	defer reader.Close()
	tx, err := reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return DatabaseHealth{}, err
	}
	defer tx.Rollback()
	h, _, err := inspectDatabaseHealth(ctx, tx)
	return h, err
}

func (s *Store) RequireCollectionHealth(ctx context.Context) error {
	if s.health.readerDSN == "" {
		return s.RequireHealthyDatabase(ctx)
	}
	h, err := s.integrity(ctx, false)
	if err != nil {
		return err
	}
	if h.Status != "healthy" {
		return ErrDatabaseMaintenanceRequired
	}
	return nil
}

// Keep storage usage and configured limits live even when integrity is cached.
func (s *Store) RecentDatabaseHealth(ctx context.Context) (DatabaseHealth, error) {
	if s.health.readerDSN == "" {
		return s.DatabaseHealth(ctx)
	}
	h, err := s.integrity(ctx, false)
	if err != nil {
		return h, err
	}
	return databaseStorageHealth(ctx, s.db, h)
}
