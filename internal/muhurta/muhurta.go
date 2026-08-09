// Package muhurta computes auspicious and inauspicious time windows.
package muhurta

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

// Window is a named muhurta interval.
type Window struct {
	Name         string          `json:"name"`
	Start        time.Time       `json:"start_time"`
	End          time.Time       `json:"end_time"`
	Inauspicious bool            `json:"inauspicious"`
	HighlyFavour bool            `json:"highly_auspicious"`
	Interval     domain.Interval `json:"-"`
}

// DayParts splits sunrise–sunset into n equal parts.
func DayParts(sunrise, sunset time.Time, n int) []domain.Interval {
	if n <= 0 || !sunset.After(sunrise) {
		return nil
	}
	total := sunset.Sub(sunrise)
	part := total / time.Duration(n)
	out := make([]domain.Interval, n)
	for i := 0; i < n; i++ {
		start := sunrise.Add(time.Duration(i) * part)
		end := start.Add(part)
		if i == n-1 {
			end = sunset
		}
		out[i] = domain.Interval{Start: start, End: end}
	}
	return out
}

// Classical South-Indian 8-part day indices (0-based) for Rahu Kalam.
var rahuPartClassical = map[time.Weekday]int{
	time.Sunday:    7,
	time.Monday:    1,
	time.Tuesday:   6,
	time.Wednesday: 4,
	time.Thursday:  5,
	time.Friday:    3,
	time.Saturday:  2,
}

var yamagandaPartClassical = map[time.Weekday]int{
	time.Sunday:    4,
	time.Monday:    3,
	time.Tuesday:   2,
	time.Wednesday: 1,
	time.Thursday:  0,
	time.Friday:    6,
	time.Saturday:  5,
}

var gulikaPartClassical = map[time.Weekday]int{
	time.Sunday:    6,
	time.Monday:    5,
	time.Tuesday:   4,
	time.Wednesday: 3,
	time.Thursday:  2,
	time.Friday:    1,
	time.Saturday:  0,
}

// Core computes Rahu, Yamaganda, Gulika, Brahma, Abhijit, and Nishita for one sunrise day.
// nextSunrise is required for Nishita (sunset → next sunrise night). If zero or not after sunset, Nishita is omitted.
func Core(sunrise, sunset time.Time, weekday time.Weekday, nextSunrise time.Time) []Window {
	parts := DayParts(sunrise, sunset, 8)
	if len(parts) != 8 {
		return nil
	}
	mk := func(name string, iv domain.Interval, inauspicious, favour bool) Window {
		return Window{
			Name: name, Start: iv.Start, End: iv.End, Interval: iv,
			Inauspicious: inauspicious, HighlyFavour: favour,
		}
	}
	out := []Window{
		mk("Rahu Kalam", parts[rahuPartClassical[weekday]], true, false),
		mk("Yamaganda", parts[yamagandaPartClassical[weekday]], true, false),
		mk("Gulika", parts[gulikaPartClassical[weekday]], true, false),
	}

	// Brahma Muhurta: 1.5 hours before sunrise ending at sunrise.
	brahmaStart := sunrise.Add(-90 * time.Minute)
	out = append(out, mk("Brahma Muhurta", domain.Interval{Start: brahmaStart, End: sunrise}, false, true))

	// Abhijit: middle 1/15 of daytime centered on solar noon midpoint.
	dayLen := sunset.Sub(sunrise)
	mid := sunrise.Add(dayLen / 2)
	half := dayLen / 30
	out = append(out, mk("Abhijit", domain.Interval{Start: mid.Add(-half), End: mid.Add(half)}, false, true))

	if nish, ok := Nishita(sunset, nextSunrise); ok {
		out = append(out, nish)
	}
	return out
}

// Nishita returns the Hindu midnight muhurta: middle 1/15 of the night
// (sunset → next sunrise), analogous to Abhijit for daytime.
func Nishita(sunset, nextSunrise time.Time) (Window, bool) {
	if !nextSunrise.After(sunset) {
		return Window{}, false
	}
	nightLen := nextSunrise.Sub(sunset)
	mid := sunset.Add(nightLen / 2)
	half := nightLen / 30 // half of night/15
	iv := domain.Interval{Start: mid.Add(-half), End: mid.Add(half)}
	return Window{
		Name: "Nishita", Start: iv.Start, End: iv.End, Interval: iv,
		Inauspicious: false, HighlyFavour: true,
	}, true
}
