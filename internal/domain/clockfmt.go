package domain

import (
	"fmt"
	"time"
)

// RoundToLocalMinute rounds t to the nearest minute in loc (≥30s up).
// Used for Drik-style display clocks; keep raw time.Time for calculations.
func RoundToLocalMinute(t time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	local := t.In(loc)
	base := time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), 0, 0, loc)
	if local.Second() >= 30 {
		return base.Add(time.Minute)
	}
	return base
}

// FormatLocalClock12 returns a rounded 12-hour local clock, e.g. "7:43 PM".
func FormatLocalClock12(t time.Time, loc *time.Location) string {
	r := RoundToLocalMinute(t, loc)
	h := r.Hour()
	ampm := "AM"
	if h >= 12 {
		ampm = "PM"
	}
	h12 := h % 12
	if h12 == 0 {
		h12 = 12
	}
	return fmt.Sprintf("%d:%02d %s", h12, r.Minute(), ampm)
}
