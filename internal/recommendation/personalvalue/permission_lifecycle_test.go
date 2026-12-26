package personalvalue

import (
	"testing"
	"time"
)

func TestPermissionLifecycle(t *testing.T) {
	for _, kind := range []string{"library", "topic"} {
		t.Run(kind, func(t *testing.T) {
			g := Grant{kind, "A", "x"}
			a := Access{}
			p := Fresh(now.Add(-time.Hour))
			e := Event{ID: "old", Item: "one", Kind: kind, Scope: g.Scope, Source: g.Source, Origin: "personal-value", Value: "valuable", Dimension: "interest:tools", At: now}
			if p.Record(e, a, now) || !a.SetLearning(g, true, p.Start) || !p.Record(e, a, now) {
				t.Fatal("opt-in")
			}
			for _, other := range []Grant{{kind, "B", "x"}, {kind, "A", "linkedin"}, {kind, "", "x"}} {
				x := e
				x.ID = "different"
				x.Scope = other.Scope
				x.Source = other.Source
				if p.Record(x, a, now) {
					t.Fatal(other)
				}
			}
			proposal := Disclosure{Grant: g, Task: "discover", Destination: "local", Dimension: e.Dimension}
			allow := map[Disclosure]bool{proposal: true}
			safe := map[string]bool{"old": false, "new": false}
			summary := func(at time.Time) int { ctx, _ := p.Summary(a, proposal, allow, safe, at); return ctx.Support }
			rank := func(at time.Time) Decision {
				return (Policy{Profile: p, Access: a}).Evaluate([]Candidate{sample("test", "x", "tools")}, at)[0]
			}
			d := rank(now)
			if d.Score <= d.Base || summary(now) != 1 {
				t.Fatal("missing contribution")
			}
			deny := now.Add(time.Minute)
			a.SetLearning(g, false, deny)
			if rank(deny).Score != d.Base || len(p.Explain(d.Trace, a, deny).Factors) != 0 || summary(deny) != 0 || len(p.Events) != 1 {
				t.Fatal("revocation")
			}
			grant := deny.Add(time.Minute)
			if a.SetLearning(g, true, p.Start) || !a.SetLearning(g, true, grant) || summary(grant) != 0 || rank(grant).Score != d.Base {
				t.Fatal("history revived")
			}
			e.ID = "new"
			e.Item = "two"
			e.At = grant
			if p.Record(e, a, grant) {
				t.Fatal("boundary")
			}
			e.At = grant.Add(time.Second)
			if !p.Record(e, a, e.At) || summary(e.At) != 1 || rank(e.At).Score <= d.Base || len(p.Explain(d.Trace, a, e.At).Factors) != 0 {
				t.Fatal("fresh grant")
			}
			proposal.Task = "explain"
			if summary(e.At) != 0 {
				t.Fatal("wrong task")
			}
			proposal.Task = "discover"
			proposal.Destination = "cloud"
			if summary(e.At) != 0 {
				t.Fatal("wrong destination")
			}
			proposal.Destination = "local"
			safe["new"] = true
			if summary(e.At) != 0 {
				t.Fatal("sensitive")
			}
			delete(safe, "new")
			if summary(e.At) != 0 {
				t.Fatal("unknown")
			}
			safe["new"] = false
			end := e.At.Add(360 * 24 * time.Hour)
			if summary(end.Add(-time.Second)) != 1 || summary(end) != 0 || len(p.Learn(a, end)) != 0 || rank(end).Score != d.Base {
				t.Fatal("expiry")
			}
		})
	}
}

func TestExpiredReplacementDoesNotRevivePriorJudgment(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	a := Access{}
	e := Event{ID: "old", Item: "same", Kind: "feedback", Source: "x", Origin: "personal-value", Value: "valuable", Dimension: "interest:tools", At: now}
	p.Record(e, a, now)
	e.ID = "new"
	e.Value = "not-useful"
	e.At = now.Add(time.Second)
	p.Record(e, a, e.At)
	d := Disclosure{Grant: Grant{"feedback", "", "x"}, Task: "explain", Destination: "local", Dimension: e.Dimension}
	count := func(at time.Time) ModelContext {
		v, _ := p.Summary(a, d, map[Disclosure]bool{d: true}, map[string]bool{"old": false, "new": false}, at)
		return v
	}
	end := e.At.Add(120 * 24 * time.Hour)
	if count(e.At).Oppose != 1 || count(end) != (ModelContext{}) || len(p.Learn(a, end)) > 0 {
		t.Fatal("old evidence revived")
	}
}

func TestMixedAgeTraceAndSummary(t *testing.T) {
	a := Access{}
	p := Fresh(now.Add(-time.Hour))
	e := Event{ID: "a", Item: "a", Kind: "feedback", Value: "not-useful", Dimension: "interest:tools", Source: "x", Origin: "personal-value", At: now}
	p.Record(e, a, now)
	e.At = now.Add(24 * time.Hour)
	e.ID = "b"
	e.Item = "b"
	p.Record(e, a, e.At)
	trace := Trace{"test", "quality passed", e.At, p.Learn(a, e.At)}
	end := now.Add(120 * 24 * time.Hour)
	d := Disclosure{Grant: Grant{"feedback", "", "x"}, Task: "explain", Destination: "local", Dimension: e.Dimension}
	counts, ok := p.Summary(a, d, map[Disclosure]bool{d: true}, map[string]bool{"a": false, "b": false}, end)
	if !ok || counts.Oppose != 1 || len(p.Explain(trace, a, end).Factors) != 0 || len(p.Learn(a, end)[Aspect{e.Dimension, "all"}].Oppose) != 1 {
		t.Fatal("expired contribution in mixed-age evidence")
	}
}
