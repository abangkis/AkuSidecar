//go:build windows

package appshell

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unsafe"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"golang.org/x/sys/windows"
)

// Independent of the single-use foreground capability. This tag only detects
// destroyed/reused HWNDs and never grants a reader exemption or activation.
// All access is serialized by captureZOrder.mu.
var readerActionPattern = regexp.MustCompile("^split_[0-9a-f]{32}$")

type readerObservation struct {
	action             string
	id                 uintptr
	start, pending     time.Time
	last               readerObservationState
	sampled, otherSeen bool
	emitted            int
}

type readerObservationState struct{ foreground, visible, minimized bool }

func (c *captureZOrder) readerEvent(o *readerObservation, kind string) {
	if o.emitted >= 32 {
		return
	}
	o.emitted++
	if o.emitted == 32 {
		kind = "truncated"
	}
	fields := operational.Fields{"action": o.action, "elapsed_ms": time.Since(o.start).Milliseconds(), "sequence": o.emitted}
	if kind == "state" {
		fields["foreground"] = o.last.foreground
		fields["visible"] = o.last.visible
		fields["minimized"] = o.last.minimized
	}
	operational.Report(c.logger, "native_reader", "window_observation", kind, fields)
}

func (c *captureZOrder) startObservation(hwnd uintptr, b captureReaderBinding) {
	action := strings.TrimPrefix(b.action, "AkuBrowser reader ")
	if c.logger == nil || !readerActionPattern.MatchString(action) {
		return
	}
	if c.observations == nil {
		c.observations = make(map[uintptr]*readerObservation)
		c.observationTag, _ = windows.UTF16PtrFromString("AkuBrowser.ReaderObservation." + fmt.Sprint(c.root))
	}
	c.endObservation(hwnd, "rebound")
	o := &readerObservation{action: action, id: b.id, start: time.Now()}
	if len(c.observations) >= 32 {
		c.readerEvent(o, "unavailable")
		return
	}
	ok, _, _ := captureSetProp.Call(hwnd, uintptr(unsafe.Pointer(c.observationTag)), b.id)
	if ok == 0 {
		c.readerEvent(o, "unavailable")
		return
	}
	c.observations[hwnd] = o
	c.readerEvent(o, "bound")
}

func (c *captureZOrder) sameObservation(hwnd uintptr, o *readerObservation) bool {
	if o == nil || !c.owns(hwnd) {
		return false
	}
	v, _, _ := captureGetProp.Call(hwnd, uintptr(unsafe.Pointer(c.observationTag)))
	return v == o.id
}

func (c *captureZOrder) endObservation(hwnd uintptr, reason string) {
	o := c.observations[hwnd]
	if o == nil {
		return
	}
	if c.sameObservation(hwnd, o) {
		captureRemoveProp.Call(hwnd, uintptr(unsafe.Pointer(c.observationTag)))
	}
	delete(c.observations, hwnd)
	c.readerEvent(o, reason)
}

func (c *captureZOrder) observeReaders(fg uintptr) {
	for hwnd, o := range c.observations {
		if time.Since(o.start) >= 15*time.Second {
			c.endObservation(hwnd, "expired")
			continue
		}
		if !c.sameObservation(hwnd, o) {
			c.endObservation(hwnd, "binding_lost")
			continue
		}
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		iconic, _, _ := isCaptureIconic.Call(hwnd)
		c.observeReaderState(o, readerObservationState{fg == hwnd, visible != 0, iconic != 0})
	}
}

func (c *captureZOrder) observeReaderState(o *readerObservation, state readerObservationState) {
	if !o.sampled || o.last != state {
		o.last = state
		o.sampled = true
		c.readerEvent(o, "state")
	}
}

func (c *captureZOrder) readerLowered(hwnd uintptr, applied bool, pending time.Time) {
	c.recordLowerAttempt(hwnd, applied, pending, c.sameObservation)
}

func (c *captureZOrder) recordLowerAttempt(hwnd uintptr, applied bool, pending time.Time, same func(uintptr, *readerObservation) bool) {
	// Record the first unrelated attempt during each watch separately. This
	// does not mean the reader caused the attempt or was moved itself.
	for reader, o := range c.observations {
		if reader != hwnd && !o.otherSeen && same(reader, o) {
			o.otherSeen = true
			c.readerEvent(o, "other_window_targeted")
		}
	}
	o := c.observations[hwnd]
	if o == nil || !same(hwnd, o) {
		return
	}
	if !applied {
		c.readerEvent(o, "lower_rejected")
		return
	}
	c.readerEvent(o, "lower_requested")
	// A pending readback from the previous action must never confirm this one.
	if pending.After(o.start) {
		o.pending = pending
	}
}

func (c *captureZOrder) readerReadback(hwnd uintptr, at time.Time, result string) {
	c.recordLowerReadback(hwnd, at, result, c.sameObservation)
}

func (c *captureZOrder) recordLowerReadback(hwnd uintptr, at time.Time, result string, same func(uintptr, *readerObservation) bool) {
	o := c.observations[hwnd]
	if o == nil || o.pending.IsZero() || !o.pending.Equal(at) || !same(hwnd, o) {
		return
	}
	o.pending = time.Time{}
	c.readerEvent(o, "lower_readback_"+result)
}
