package engine

import (
	"sync"
	"time"
)

// operationLock keeps the existing exclusive gate. Only Settings waits collect
// attribution. The metadata mutex is never held while waiting for the gate.
type operationLock struct {
	gate    sync.Mutex
	meta    sync.Mutex
	owner   string
	since   time.Time
	waiting map[*settingsWait]struct{}
}

type settingsWait struct {
	start   time.Time
	longest time.Duration
	detail  SettingsLockWait
}

// SettingsLockWait describes the single acquisition with the largest observed
// overlap, not the sum of unrelated holds or the entire time spent queuing.
type SettingsLockWait struct {
	Holder    string `json:"holder"`
	HoldMS    int64  `json:"holdMs"`
	OverlapMS int64  `json:"overlapMs"`
	Holds     int    `json:"holds"`
}

func (w *settingsWait) observe(name string, since, end time.Time) {
	start := since
	if w.start.After(start) {
		start = w.start
	}
	overlap := end.Sub(start)
	if overlap <= 0 {
		return
	}
	w.detail.Holds++
	if overlap > w.longest {
		w.longest = overlap
		w.detail.Holder = name
		w.detail.HoldMS = end.Sub(since).Milliseconds()
		w.detail.OverlapMS = overlap.Milliseconds()
	}
}

func (m *operationLock) lockFor(operation string) {
	m.gate.Lock()
	m.acquired(operation, nil)
}

func (m *operationLock) tryLockFor(operation string) bool {
	if !m.gate.TryLock() {
		return false
	}
	m.acquired(operation, nil)
	return true
}

func (m *operationLock) acquired(operation string, wait *settingsWait) {
	m.meta.Lock()
	delete(m.waiting, wait)
	m.owner, m.since = operation, time.Now()
	m.meta.Unlock()
}

func (m *operationLock) lockSettings(timing *SettingsSaveTiming) {
	w := &settingsWait{start: time.Now()}
	m.meta.Lock()
	if m.waiting == nil {
		m.waiting = make(map[*settingsWait]struct{})
	}
	m.waiting[w] = struct{}{}
	m.meta.Unlock()
	m.gate.Lock()
	elapsed := time.Since(w.start)
	m.acquired("SaveSettingsTimed", w)
	*timing = SettingsSaveTiming{WaitMS: elapsed.Milliseconds()}
	if w.detail.Holds > 0 {
		timing.LockWait = &w.detail
	}
}

func (m *operationLock) Unlock() {
	m.meta.Lock()
	if len(m.waiting) != 0 {
		end := time.Now()
		for w := range m.waiting {
			w.observe(m.owner, m.since, end)
		}
	}
	m.owner = ""
	m.gate.Unlock()
	m.meta.Unlock()
}
