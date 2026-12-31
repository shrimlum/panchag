package muhurta

import "time"

// HoraSlot is one planetary hour (hora).
type HoraSlot struct {
	Index      int       `json:"index"` // 1–24 from sunrise
	Lord       string    `json:"lord"`
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
	DayHora    bool      `json:"day_hora"`
}

// Chaldean order of planetary hour lords.
var horaLords = []string{"Saturn", "Jupiter", "Mars", "Sun", "Venus", "Mercury", "Moon"}

var dayLord = map[time.Weekday]string{
	time.Sunday:    "Sun",
	time.Monday:    "Moon",
	time.Tuesday:   "Mars",
	time.Wednesday: "Mercury",
	time.Thursday:  "Jupiter",
	time.Friday:    "Venus",
	time.Saturday:  "Saturn",
}

func lordIndex(name string) int {
	for i, l := range horaLords {
		if l == name {
			return i
		}
	}
	return 0
}

// Hora divides sunrise→nextSunrise into 24 equal planetary hours.
// Lords start with the weekday lord at sunrise, then follow Chaldean order.
func Hora(sunrise, sunset, nextSunrise time.Time, weekday time.Weekday) []HoraSlot {
	if !nextSunrise.After(sunrise) {
		return nil
	}
	total := nextSunrise.Sub(sunrise)
	slot := total / 24
	startLord := dayLord[weekday]
	idx := lordIndex(startLord)
	out := make([]HoraSlot, 24)
	for i := 0; i < 24; i++ {
		start := sunrise.Add(time.Duration(i) * slot)
		end := start.Add(slot)
		if i == 23 {
			end = nextSunrise
		}
		lord := horaLords[(idx+i)%7]
		out[i] = HoraSlot{
			Index:   i + 1,
			Lord:    lord,
			Start:   start,
			End:     end,
			DayHora: !start.Before(sunrise) && start.Before(sunset),
		}
	}
	return out
}
