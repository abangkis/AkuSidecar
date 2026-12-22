// Package capturebudget projects allocations from the ordered command ledger.
// It owns no browser access, model work, scheduler state or quota mutations.
package capturebudget

import (
	"errors"
	"sort"
	"time"
)

const (
	DeadlineMS    int64 = 95000
	AIWindowMS    int64 = DeadlineMS - 5000 // Leave the final five seconds for Timeline commit.
	BrowserMS     int64 = 45000
	MaxKeys             = 12
	TokenCap      int64 = 100000
	SharedReserve int64 = 25000
)

type Command struct {
	Source               string
	Queued, Claimed, End time.Time
	Status               string
	Keys                 []string
	// An unclaimed command never obtained browser authority.
	Guard string
}

type Batch struct {
	Start, End               time.Time
	Sources                  []string
	Commands                 []Command
	DailyLeft, AutomaticLeft int64
	Reasoning, Shared        int64
	MissingUsage             bool
}

type Receipt struct {
	Version      int       `json:"version"`
	Elapsed      int64     `json:"elapsedMs"`
	Browser      int64     `json:"browserMs"`
	Keys         int       `json:"keys"`
	TokenLimit   int64     `json:"tokenLimit"`
	Protected    int64     `json:"sharedReserve"`
	Reasoning    int64     `json:"reasoningTokens"`
	Shared       int64     `json:"sharedTokens"`
	Intelligence string    `json:"intelligence"`
	TimeExceeded bool      `json:"timeExceeded"`
	Profiles     []Profile `json:"profiles"`

	Resolver *ResolverShadow `json:"resolver,omitempty"`
}

type Profile struct {
	FloorMS   int64      `json:"floorMs"`
	FloorKeys int        `json:"floorKeys"`
	Decisions []Decision `json:"decisions"`
}

type Decision struct {
	Status       string `json:"commandStatus,omitempty"`
	WaitMS       int64  `json:"queueMs"`
	PoolMS       int64  `json:"poolUsedMs"`
	PoolKeys     int    `json:"poolUsedKeys"`
	Source       string `json:"source"`
	Reason       string `json:"reason"`
	GrantMS      int64  `json:"grantMs"`
	GrantKeys    int    `json:"grantKeys"`
	UsedMS       int64  `json:"usedMs"`
	UsedKeys     int    `json:"usedKeys"`
	ReturnedMS   int64  `json:"returnedMs"`
	ReturnedKeys int    `json:"returnedKeys"`
}

const protectedFloorMS int64 = 12000

func Project(b Batch) (Receipt, error) {
	return projectProfiles(b, protectedFloorMS, 10000)
}

func projectProfiles(b Batch, floors ...int64) (Receipt, error) {
	if len(b.Sources) == 0 || b.Start.IsZero() || b.End.Before(b.Start) || b.Reasoning < 0 || b.Shared < 0 {
		return Receipt{}, errors.New("invalid shadow batch")
	}
	seen := map[string]map[string]bool{}
	for _, s := range b.Sources {
		if s == "" || seen[s] != nil {
			return Receipt{}, errors.New("invalid shadow source")
		}
		seen[s] = map[string]bool{}
	}
	limit := max(int64(0), min(TokenCap, b.DailyLeft, b.AutomaticLeft))
	out := Receipt{Version: 1, Elapsed: b.End.Sub(b.Start).Milliseconds(), TokenLimit: limit,
		Protected: min(SharedReserve, limit), Reasoning: b.Reasoning, Shared: b.Shared, Intelligence: "fits"}
	out.TimeExceeded = out.Elapsed > DeadlineMS
	switch {
	case b.MissingUsage:
		out.Intelligence = "unknown"
	case limit == 0:
		out.Intelligence = "quota"
	case b.Reasoning > limit-out.Protected:
		out.Intelligence = "source_limit"
	case b.Shared > limit-b.Reasoning:
		out.Intelligence = "shared_limit"
	}
	commands := append([]Command(nil), b.Commands...)
	sort.SliceStable(commands, func(i, j int) bool { return commands[i].Claimed.Before(commands[j].Claimed) })
	measured := make([]Decision, len(commands))
	for i, c := range commands {
		keys := seen[c.Source]
		if keys == nil {
			return Receipt{}, errors.New("unknown shadow source")
		}
		d := Decision{Source: c.Source, Reason: c.Guard, Status: c.Status}
		if !c.Queued.IsZero() {
			until := c.Claimed
			if until.IsZero() {
				until = c.End
			}
			if !until.IsZero() {
				d.WaitMS = max(int64(0), until.Sub(c.Queued).Milliseconds())
			}
		}
		if c.Claimed.IsZero() {
			if d.Reason == "" {
				d.Reason = "unclaimed"
			}
		} else {
			if c.Claimed.Before(b.Start) || c.End.Before(c.Claimed) || c.End.After(b.End) {
				return Receipt{}, errors.New("invalid shadow interval")
			}
			d.UsedMS = c.End.Sub(c.Claimed).Milliseconds()
			for _, key := range c.Keys {
				if key == "" {
					return Receipt{}, errors.New("missing shadow evidence key")
				}
				if !keys[key] {
					keys[key] = true
					d.UsedKeys++
				}
			}
			out.Browser += d.UsedMS
			out.Keys += d.UsedKeys
		}
		measured[i] = d
	}
	for _, floor := range floors {
		out.Profiles = append(out.Profiles, allocate(b, commands, measured, limit, floor))
	}
	return out, nil
}

// An open claim holds its entire grant. Settlement replaces that hold with
// measured consumption, including overruns and work the shadow would deny.
// A peer's minimum remains protected until its first grant. Subsequent requests
// compete for returned capacity without inspecting future observations.
func allocate(b Batch, commands []Command, measured []Decision, limit, floor int64) Profile {
	n := len(b.Sources)
	p := Profile{FloorMS: min(floor, BrowserMS/int64(n)), FloorKeys: min(2, MaxKeys/n), Decisions: append([]Decision{}, measured...)}
	started := map[string]bool{}
	for i, c := range commands {
		d := &p.Decisions[i]
		if d.Reason != "" {
			continue
		}
		ms, slots := BrowserMS, MaxKeys
		active := false
		for j, prior := range p.Decisions[:i] {
			if commands[j].End.After(c.Claimed) {
				ms -= prior.GrantMS
				slots -= prior.GrantKeys
				if prior.Source == c.Source {
					active = true
				}
			} else {
				ms -= prior.UsedMS
				slots -= prior.UsedKeys
			}
		}
		for _, s := range b.Sources {
			if s != c.Source && !started[s] {
				ms -= p.FloorMS
				slots -= p.FloorKeys
			}
		}
		remaining := DeadlineMS - c.Claimed.Sub(b.Start).Milliseconds()
		switch {
		case active:
			d.Reason = "in_flight"
		case limit == 0:
			d.Reason = "quota"
		case remaining <= 0:
			d.Reason = "deadline"
		case ms <= 0:
			d.Reason = "browser_limit"
		case slots <= 0:
			d.Reason = "key_limit"
		default:
			baseMS, baseKeys := p.FloorMS, p.FloorKeys
			if started[c.Source] {
				baseMS, baseKeys = 0, 0
			}
			started[c.Source] = true
			d.GrantMS = min(ms, remaining)
			d.GrantKeys = slots
			d.PoolMS = max(int64(0), min(d.GrantMS, d.UsedMS)-baseMS)
			d.PoolKeys = max(0, min(d.GrantKeys, d.UsedKeys)-baseKeys)
			d.ReturnedMS = max(int64(0), d.GrantMS-d.UsedMS)
			d.ReturnedKeys = max(0, d.GrantKeys-d.UsedKeys)
			d.Reason = "fits"
			if d.UsedMS > d.GrantMS || d.UsedKeys > d.GrantKeys {
				d.Reason = "partial"
			}
		}
	}
	return p
}
