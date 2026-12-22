package recommendation

import (
	"reflect"
	"testing"
	"time"
)

func TestDeliveryPreview(t *testing.T) {
	local := time.FixedZone("WIB", 7*3600)
	at := func(hour int) time.Time { return time.Date(2026, 12, 22, hour, 0, 0, 0, local) }
	rules := DeliveryRules{Quiet: &QuietHours{22 * 60, 7 * 60}}
	items := []DeliveryEvent{
		{"a", true, true, false, true}, {"b", true, true, true, false}, {"a", true, true, true, true},
		{"c", true, true, false, true}, {"d", false, true, true, true}, {"e", true, false, true, true},
		{"sent", true, true, true, true}, {"", true, true, true, true},
	}
	delivered := map[string]bool{"sent": true}
	check := func(hour int, want DeliveryPlan) {
		t.Helper()
		got := PreviewDelivery(at(hour), rules, items, delivered)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("hour %d got %+v want %+v", hour, got, want)
		}
	}
	check(10, DeliveryPlan{})
	rules.DigestEnabled = true
	rules.AlertsEnabled = true
	check(10, DeliveryPlan{})
	rules.DigestApproved = true
	check(10, DeliveryPlan{})
	rules.DigestDue = true
	check(10, DeliveryPlan{Digest: []string{"a", "b", "c"}})
	rules.AlertsApproved = true
	both := DeliveryPlan{Digest: []string{"b", "c"}, Alerts: []string{"a"}}
	check(7, both)
	check(21, both)
	check(22, DeliveryPlan{})
	check(6, DeliveryPlan{})
	rules.Quiet = &QuietHours{8 * 60, 9 * 60}
	check(8, DeliveryPlan{})
	check(9, both)
	rules.Quiet = &QuietHours{0, 0}
	check(9, DeliveryPlan{})
	rules.Quiet = nil
	rules.DigestEnabled = false
	check(9, DeliveryPlan{Alerts: []string{"a"}})
	rules.AlertsEnabled = false
	check(9, DeliveryPlan{})
}
