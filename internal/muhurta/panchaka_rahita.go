package muhurta

import "time"

// PanchakaRahitaWindow is an auspicious daytime slot that mitigates Panchak dosha.
type PanchakaRahitaWindow struct {
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
	Weekday    string    `json:"weekday,omitempty"`
}

// Classical 8-part daytime indices (0-based) that are Panchaka-rahita by weekday.
// Source: common Nepali/North-Indian almanac tables (day = sunrise→sunset).
var panchakaRahitaParts = map[time.Weekday][]int{
	time.Sunday:    {0, 1, 3},
	time.Monday:    {0, 2, 4},
	time.Tuesday:   {1, 3, 5},
	time.Wednesday: {2, 4, 6},
	time.Thursday:  {0, 3, 5},
	time.Friday:    {1, 4, 6},
	time.Saturday:  {0, 2, 5},
}

// PanchakaRahita returns rahita daytime windows for weekday (always computed;
// callers may ignore when Panchak flag is inactive).
func PanchakaRahita(sunrise, sunset time.Time, weekday time.Weekday) []PanchakaRahitaWindow {
	parts := DayParts(sunrise, sunset, 8)
	if len(parts) != 8 {
		return nil
	}
	idxs := panchakaRahitaParts[weekday]
	out := make([]PanchakaRahitaWindow, 0, len(idxs))
	for _, i := range idxs {
		if i < 0 || i >= len(parts) {
			continue
		}
		out = append(out, PanchakaRahitaWindow{
			Start: parts[i].Start, End: parts[i].End, Weekday: weekday.String(),
		})
	}
	return out
}
