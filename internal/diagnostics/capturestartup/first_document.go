package capturestartup

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const requestFile = "aku-first-capture-trace.once"
const maxTraceBytes = 8 << 20

type ChromeObservation struct {
	trace   *Trace
	file    string
	hostURL string
	id      string
}

// PrepareChromeObservation consumes an empty one-shot marker beside the dev
// executable. A nil Trace is also the production/unsupported-platform gate.
func (t *Trace) PrepareChromeObservation(executable, profile, hostURL string, trustedOrigins []string) *ChromeObservation {
	if t == nil || executable == "" {
		return nil
	}
	marker := filepath.Join(filepath.Dir(executable), requestFile)
	info, err := os.Lstat(marker)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
		return nil
	}
	if err := os.Remove(marker); err != nil {
		return nil
	}
	if len(trustedOrigins) != 1 {
		t.staticCheck(unverified("unknown_identity"))
		return nil
	}
	origin := strings.ToLower(strings.TrimSpace(trustedOrigins[0]))
	id, ok := strings.CutPrefix(strings.TrimSuffix(origin, "/"), "chrome-extension://")
	if !ok || !extensionID.MatchString(id) {
		t.staticCheck(unverified("unknown_identity"))
		return nil
	}
	// Keep temporary browser output under the capture profile's own access
	// boundary. Never write to a system temp directory or reuse another run.
	dir, err := os.MkdirTemp(profile, "aku-first-document-")
	if err != nil {
		t.staticCheck(unverified("trace_directory_unavailable"))
		return nil
	}
	return &ChromeObservation{trace: t, file: filepath.Join(dir, "startup.json"), hostURL: hostURL, id: id}
}

func (o *ChromeObservation) Flags() []string {
	if o == nil {
		return nil
	}
	return []string{"--trace-startup=extensions,navigation", "--trace-startup-format=json", "--trace-startup-duration=6", "--trace-startup-file=" + o.file}
}

func (o *ChromeObservation) LaunchFailed() {
	if o != nil {
		o.finish(unverified("launch_failed"))
	}
}

// Observe never delays the launch or changes the browser's navigation.
func (o *ChromeObservation) Observe(ctx context.Context) {
	if o == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	timer := time.NewTimer(6 * time.Second)
	defer timer.Stop()
	reason := "trace_unavailable"
	for {
		select {
		case <-ctx.Done():
			o.finish(unverified(reason))
			return
		case <-timer.C:
			raw, err := readChromeTrace(o.file)
			switch {
			case err == nil && json.Valid(raw):
				o.finish(classifyChromeTrace(raw, o.hostURL, o.id))
				return
			case errors.Is(err, errTraceOversized):
				o.finish(unverified("trace_oversized"))
				return
			case err == nil:
				reason = "incomplete_trace"
			}
			timer.Reset(500 * time.Millisecond)
		}
	}
}

var errTraceOversized = errors.New("startup trace too large")

func readChromeTrace(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxTraceBytes+1))
	if len(data) > maxTraceBytes {
		return nil, errTraceOversized
	}
	return data, err
}

func (o *ChromeObservation) finish(result checkResult) {
	removeErr := os.Remove(o.file)
	dirErr := os.Remove(filepath.Dir(o.file))
	if (removeErr != nil && !errors.Is(removeErr, os.ErrNotExist)) || dirErr != nil {
		o.trace.record("trace_cleanup_failed", nil)
	}
	o.trace.staticCheck(result)
}
