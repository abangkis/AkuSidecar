//go:build windows

package appshell

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"time"
)

func TestReaderObservationDoesNotGrantOrRetainForeground(t *testing.T) {
	var out bytes.Buffer
	now := time.Now()
	o := &readerObservation{action: "split_" + strings.Repeat("a", 32), id: 12345678, start: now}
	c := captureZOrder{logger: log.New(&out, "", 0), observations: map[uintptr]*readerObservation{98765432: o}}
	if c.isReader(98765432) {
		t.Fatal("diagnostic tag authorized a reader")
	}
	same := func(hwnd uintptr, observed *readerObservation) bool { return hwnd == 98765432 && observed == o }
	lost := func(uintptr, *readerObservation) bool { return false }
	c.observeReaderState(o, readerObservationState{true, true, false})
	c.observeReaderState(o, readerObservationState{true, true, false})
	c.observeReaderState(o, readerObservationState{false, true, true})
	c.recordLowerAttempt(100, true, now, same)
	c.recordLowerAttempt(98765432, true, now, lost)
	if o.emitted != 3 || strings.Contains(out.String(), "lower_requested") {
		t.Fatal(out.String())
	}
	c.recordLowerAttempt(98765432, false, time.Time{}, same)
	before := now.Add(-time.Second)
	c.recordLowerAttempt(98765432, true, before, same)
	c.recordLowerReadback(98765432, before, "verified", same)
	if strings.Contains(out.String(), "readback") {
		t.Fatal("old action attributed", out.String())
	}
	at := now.Add(time.Millisecond)
	c.recordLowerAttempt(98765432, true, at, same)
	c.recordLowerReadback(98765432, at, "verified", lost)
	c.recordLowerReadback(98765432, at, "unverified", same)
	c.recordLowerReadback(98765432, at, "verified", same)
	for _, needle := range []string{o.action, "other_window_targeted", "lower_rejected", "lower_readback_unverified", `"minimized":true`, `"foreground":false`} {
		if !strings.Contains(out.String(), needle) {
			t.Fatal(needle, out.String())
		}
	}
	for _, needle := range []string{"98765432", "12345678", "lower_readback_verified"} {
		if strings.Contains(out.String(), needle) {
			t.Fatal(needle, out.String())
		}
	}
	c.recordLowerAttempt(98765432, true, at, same)
	c.recordLowerReadback(98765432, at, "verified", same)
	if strings.Count(out.String(), "lower_readback_verified") != 1 {
		t.Fatal(out.String())
	}
	for i := 0; i < 60; i++ {
		c.observeReaderState(o, readerObservationState{minimized: i%2 == 0})
	}
	if o.emitted != 32 || strings.Count(out.String(), "truncated") != 1 {
		t.Fatal(o.emitted)
	}
}

func TestReaderObservationRejectsUntrustedMarker(t *testing.T) {
	var out bytes.Buffer
	c := captureZOrder{logger: log.New(&out, "", 0)}
	c.startObservation(0, captureReaderBinding{action: "AkuBrowser reader split_PRIVATE"})
	if len(c.observations) != 0 || out.Len() != 0 {
		t.Fatal("raw marker escaped")
	}
}
