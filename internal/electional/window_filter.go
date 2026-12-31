package electional

import (
	"time"
)

const defaultMinWindowMinutes = 5

// FilterWindows drops intervals that are too short or start too late in local time.
func FilterWindows(wins []ScoredWindow, rule PurposeRule, loc *time.Location) []ScoredWindow {
	minDur := time.Duration(rule.MinWindowMinutes) * time.Minute
	if minDur <= 0 && rule.UIMode == "year_calendar" {
		minDur = defaultMinWindowMinutes * time.Minute
	}
	var out []ScoredWindow
	for _, w := range wins {
		if minDur > 0 && w.End.Sub(w.Start) < minDur {
			continue
		}
		if rule.MaxStartHour > 0 && loc != nil {
			h := w.Start.In(loc).Hour()
			if h >= rule.MaxStartHour {
				continue
			}
		}
		if len(rule.ForbidLagnaSigns) > 0 && lagnaForbidden(rule.ForbidLagnaSigns, w.LagnaSign) {
			continue
		}
		out = append(out, w)
	}
	return out
}

func lagnaForbidden(forbid []string, sign string) bool {
	if sign == "" {
		return false
	}
	for _, f := range forbid {
		if f == sign {
			return true
		}
	}
	return false
}
