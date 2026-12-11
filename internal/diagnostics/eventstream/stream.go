// Package eventstream frames bounded diagnostic lines and forwards events without blocking their producer.
package eventstream

import (
	"bytes"
	"context"
	"io"
	"time"
)

// Lines calls consume synchronously for each complete line within the byte limit.
// Each writer belongs to one stream. The callback may use the bytes until it returns.
func Lines(limit int, consume func([]byte)) io.Writer {
	return &lineWriter{limit: limit, consume: consume}
}

// os/exec serializes writes to this per-process stream. Drop an oversized line
// through its delimiter so a valid-looking suffix cannot become a new event.
type lineWriter struct {
	limit     int
	consume   func([]byte)
	line      []byte
	oversized bool
}

func (w *lineWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		part, rest, complete := bytes.Cut(p, []byte{'\n'})
		p = rest
		if len(w.line)+len(part) > w.limit {
			w.oversized = true
		}
		if !w.oversized {
			w.line = append(w.line, part...)
		}
		if complete {
			if !w.oversized {
				w.consume(w.line)
			}
			w.line = w.line[:0]
			w.oversized = false
		}
	}
	return n, nil
}

// Offer drops the event when the receiving queue is full.
func Offer[T any](queue chan<- T, event T) {
	select {
	case queue <- event:
	default:
	}
}

// Drain delivers at most limit events per window. Cancellation ends the drain.
func Drain[T any](ctx context.Context, events <-chan T, limit int, window time.Duration, emit func(T)) {
	var windowEnd time.Time
	count := 0
	for {
		select {
		case <-ctx.Done():
			return
		case e, open := <-events:
			if !open {
				return
			}
			now := time.Now()
			if !now.Before(windowEnd) {
				count = 0
				windowEnd = now.Add(window)
			}
			if count < limit {
				count++
				emit(e)
			}
		}
	}
}
