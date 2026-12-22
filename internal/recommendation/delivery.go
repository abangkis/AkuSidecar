package recommendation

import (
	"strings"
	"time"
)

// DeliveryRules is a simulation input, never a permission grant.
type DeliveryRules struct {
	DigestApproved, DigestEnabled, DigestDue bool
	AlertsApproved, AlertsEnabled            bool
	Quiet                                    *QuietHours
}

// QuietHours uses local minutes since midnight, start inclusive and end exclusive.
type QuietHours struct{ Start, End int }

func (q *QuietHours) blocks(now time.Time) bool {
	if q == nil {
		return false
	}
	if q.Start < 0 || q.Start >= 1440 || q.End < 0 || q.End >= 1440 || q.Start == q.End {
		return true
	}
	minute := now.Hour()*60 + now.Minute()
	if q.Start < q.End {
		return minute >= q.Start && minute < q.End
	}
	return minute >= q.Start || minute < q.End
}

type DeliveryEvent struct {
	EventID                                     string
	Resolved, Relevant, Verified, TimeSensitive bool
}

type DeliveryPlan struct{ Digest, Alerts []string }

// PreviewDelivery only considers additional channels for already admitted items.
// The caller supplies local time and confirmed deliveries. No content, I/O or queue.
func PreviewDelivery(now time.Time, rules DeliveryRules, items []DeliveryEvent, delivered map[string]bool) DeliveryPlan {
	var plan DeliveryPlan
	if now.IsZero() || rules.Quiet.blocks(now) {
		return plan
	}
	alerts := rules.AlertsApproved && rules.AlertsEnabled
	digest := rules.DigestApproved && rules.DigestEnabled && rules.DigestDue
	var order []string
	urgent := make(map[string]bool)
	for _, item := range items {
		id := strings.TrimSpace(item.EventID)
		if id == "" || delivered[id] || !item.Resolved || !item.Relevant {
			continue
		}
		if _, ok := urgent[id]; !ok {
			order = append(order, id)
		}
		urgent[id] = urgent[id] || (item.Verified && item.TimeSensitive)
	}
	for _, id := range order {
		if alerts && urgent[id] {
			plan.Alerts = append(plan.Alerts, id)
		} else if digest {
			plan.Digest = append(plan.Digest, id)
		}
	}
	return plan
}
