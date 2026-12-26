package personalvalue

import "github.com/abangkis/AkuSidecar/internal/capturebudget"

type Supply struct {
	Source                       string
	Failed                       bool
	Captured, Eligible, Selected int
	PlannedMS, UnusedMS          int64
}

func (s Supply) Gap() string {
	switch {
	case s.Failed:
		return "capture failure"
	case s.Selected < 0 || s.Eligible < s.Selected || s.Captured < s.Eligible:
		return "unknown"
	case s.Captured == 0:
		return "no supply"
	case s.Eligible == 0:
		return "no eligible supply"
	case s.Selected == 0:
		return "ranking loss"
	default:
		return "served"
	}
}

// Transfer is a suggestion for a future cycle only. Never alter issued grants,
// key ceilings or deadlines. The host must revalidate consent and budgets.
type Transfer struct {
	From, To  string
	BrowserMS int64
}

func SuggestTransfer(from, to Supply) Transfer {
	if from.Source == "" || to.Source == "" || from.Source == to.Source || from.Gap() != "no supply" || to.Gap() != "served" || to.UnusedMS != 0 {
		return Transfer{}
	}
	if from.PlannedMS > capturebudget.BrowserMS || from.UnusedMS > from.PlannedMS || to.PlannedMS < 1 {
		return Transfer{}
	}
	n := min(from.UnusedMS, from.PlannedMS-1, capturebudget.BrowserMS-to.PlannedMS)
	if n <= 0 {
		return Transfer{}
	}
	return Transfer{from.Source, to.Source, n}
}
