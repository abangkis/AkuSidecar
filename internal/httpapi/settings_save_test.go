package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func putSettingsFixture(t *testing.T, s *Server, settings domain.Settings) (time.Duration, bool) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"settings": settings})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewReader(payload))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	start := time.Now()
	if err := s.saveSettings(w, r); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	var result struct {
		RetentionFailed bool            `json:"retentionFailed"`
		Settings        domain.Settings `json:"settings"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Settings.StreamWidth != settings.StreamWidth {
		t.Fatal("unexpected stream width")
	}
	return elapsed, result.RetentionFailed
}

func TestSettingsSaveMaintenance(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	ctx := context.Background()
	value, err := f.s.engine.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	f.s.logger.SetOutput(&out)
	check := func(ran, failed bool) {
		t.Helper()
		out.Reset()
		_, warning := putSettingsFixture(t, f.s, value)
		if warning != failed {
			t.Fatalf("retention warning %t", warning)
		}
		var event struct {
			Operation, Outcome string
			Detail             map[string]any
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(out.String(), "sidecar_activity ")), &event); err != nil {
			t.Fatal(err)
		}
		if event.Operation != "settings_save" || event.Detail["retentionRan"] != ran || event.Detail["persisted"] != true || (event.Outcome == "retention_failed") != failed {
			t.Fatal(out.String())
		}
		for _, key := range []string{"preflightMs", "waitMs", "validateMs", "writeMs", "applyMs", "retentionMs", "totalMs"} {
			if n, ok := event.Detail[key].(float64); !ok || n < 0 {
				t.Fatalf("missing duration %s", key)
			}
		}
		if strings.Contains(out.String(), "streamWidth") || strings.Contains(out.String(), "private-test") {
			t.Fatal("private settings leaked")
		}
	}
	value.StreamWidth = "wide"
	check(false, false)
	value.KnowledgeRetentionDays = 60
	check(true, false)
	check(false, false)
	if _, err := f.db.Exec("CREATE TRIGGER fail_cleanup BEFORE UPDATE ON meta WHEN OLD.key='schema_version' BEGIN SELECT RAISE(ABORT, 'private-test'); END"); err != nil {
		t.Fatal(err)
	}
	value.StreamWidth = "compact"
	check(false, false)
	value.KnowledgeStorageLimitMB = 200
	check(true, true)
	got, err := f.s.engine.Settings(ctx)
	if err != nil || got.KnowledgeStorageLimitMB != 200 {
		t.Fatal("save should survive cleanup failure", err)
	}
}

// Exercise real SQLite maintenance without copying a reader's database.
func TestSettingsSaveLatency(t *testing.T) {
	if testing.Short() {
		t.Skip("large synthetic database")
	}
	f := newHTTPTimelineFixture(t)
	if _, err := f.db.Exec("CREATE TABLE settings_padding AS SELECT zeroblob(33554432) AS data"); err != nil {
		t.Fatal(err)
	}
	value, err := f.s.engine.Settings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"compact", "wide", "social"} {
		value.StreamWidth = mode
		elapsed, failed := putSettingsFixture(t, f.s, value)
		if failed {
			t.Fatal("unexpected retention error")
		}
		t.Logf("%s handler %v", mode, elapsed)
	}
}
