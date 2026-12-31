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
	StartLocal   string          `json:"start_local,omitempty"`
	EndLocal     string          `json:"end_local,omitempty"`
	Inauspicious bool            `json:"inauspicious"`
	HighlyFavour bool            `json:"highly_auspicious"`
	Interval     domain.Interval `json:"-"`
}

// YogaWindow is a timed day-yoga interval.
type YogaWindow struct {
	Name       string    `json:"name"`
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
	Auspicious bool      `json:"auspicious"`
}

// DayFlag is a whole-day yoga marker (Panchak, Ganda Mool, Vinchudo).
type DayFlag struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Note   string `json:"note,omitempty"`
}

// DayParts splits [start, end] into n equal parts.
func DayParts(start, end time.Time, n int) []domain.Interval {
	if n <= 0 || !end.After(start) {
		return nil
	}
	total := end.Sub(start)
	part := total / time.Duration(n)
	out := make([]domain.Interval, n)
	for i := 0; i < n; i++ {
		s := start.Add(time.Duration(i) * part)
		e := s.Add(part)
		if i == n-1 {
			e = end
		}
		out[i] = domain.Interval{Start: s, End: e}
	}
	return out
}

func muhurtaSlot(parts []domain.Interval, index int) (domain.Interval, bool) {
	if index < 0 || index >= len(parts) {
		return domain.Interval{}, false
	}
	return parts[index], true
}

const (
	// Smṛti Sandhyākāla: 1 ghaṭī = 24 minutes.
	ghati = 24 * time.Minute
	// Prātaḥ: sunrise − 2 ghaṭī → sunrise + 1 ghaṭī.
	pratahSandhyaBefore = 2 * ghati
	pratahSandhyaAfter  = 1 * ghati
	// Madhyāhna / Ratri: ±1½ ghaṭī around solar noon / midnight.
	sandhyaHalfSpan = ghati + ghati/2
	// Sāyaṃ: sunset − 1 ghaṭī → sunset + 2 ghaṭī.
	sayahnaSandhyaBefore = 1 * ghati
	sayahnaSandhyaAfter  = 2 * ghati
	godhuliAfterSunset   = 21 * time.Minute
	// 0-based indices into a 15-part day/night (Drik: Vijaya = 11th day, Brahma = 14th night).
	vijayaDaySlot   = 10
	brahmaNightSlot = 13
)

// Classical South-Indian 8-part day indices (0-based).
var rahuPartClassical = map[time.Weekday]int{
	time.Sunday: 7, time.Monday: 1, time.Tuesday: 6, time.Wednesday: 4,
	time.Thursday: 5, time.Friday: 3, time.Saturday: 2,
}

var yamagandaPartClassical = map[time.Weekday]int{
	time.Sunday: 4, time.Monday: 3, time.Tuesday: 2, time.Wednesday: 1,
	time.Thursday: 0, time.Friday: 6, time.Saturday: 5,
}

var gulikaPartClassical = map[time.Weekday]int{
	time.Sunday: 6, time.Monday: 5, time.Tuesday: 4, time.Wednesday: 3,
	time.Thursday: 2, time.Friday: 1, time.Saturday: 0,
}

// Core computes classical muhurta windows for one sunrise panchang day.
// prevSunset is required for Brahma (night partition ending at sunrise).
func Core(sunrise, sunset time.Time, weekday time.Weekday, prevSunset, nextSunrise time.Time) []Window {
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

	if prevSunset.Before(sunrise) {
		night15 := DayParts(prevSunset, sunrise, 15)
		if iv, ok := muhurtaSlot(night15, brahmaNightSlot); ok {
			out = append(out, mk("Brahma Muhurta", iv, false, true))
		}
	}

	out = append(out, mk("Pratah Sandhya",
		domain.Interval{Start: sunrise.Add(-pratahSandhyaBefore), End: sunrise.Add(pratahSandhyaAfter)},
		false, false))

	dayLen := sunset.Sub(sunrise)
	noon := sunrise.Add(dayLen / 2)
	out = append(out, mk("Madhyahna Sandhya",
		domain.Interval{Start: noon.Add(-sandhyaHalfSpan), End: noon.Add(sandhyaHalfSpan)},
		false, false))

	// Abhijit: middle 1/15 of daytime (electional; distinct from Madhyahna Sandhya).
	half := dayLen / 30
	out = append(out, mk("Abhijit",
		domain.Interval{Start: noon.Add(-half), End: noon.Add(half)},
		false, true))

	day15 := DayParts(sunrise, sunset, 15)
	if iv, ok := muhurtaSlot(day15, vijayaDaySlot); ok {
		out = append(out, mk("Vijaya Muhurta", iv, false, true))
	}
	for _, oneBased := range durMuhurtamSlot[weekday] {
		if iv, ok := muhurtaSlot(day15, oneBased-1); ok {
			out = append(out, mk("Dur Muhurtam", iv, true, false))
		}
	}

	out = append(out, mk("Godhuli Muhurta",
		domain.Interval{Start: sunset, End: sunset.Add(godhuliAfterSunset)},
		false, true))
	out = append(out, mk("Sayahna Sandhya",
		domain.Interval{
			Start: sunset.Add(-sayahnaSandhyaBefore),
			End:   sunset.Add(sayahnaSandhyaAfter),
		},
		false, false))

	if nextSunrise.After(sunset) {
		midnight := sunset.Add(nextSunrise.Sub(sunset) / 2)
		out = append(out, mk("Ratri Sandhya",
			domain.Interval{Start: midnight.Add(-sandhyaHalfSpan), End: midnight.Add(sandhyaHalfSpan)},
			false, false))
	}

	if nish, ok := Nishita(sunset, nextSunrise); ok {
		out = append(out, nish)
	}
	return out
}

// Nishita is the middle 1/15 of the night (sunset → next sunrise).
func Nishita(sunset, nextSunrise time.Time) (Window, bool) {
	if !nextSunrise.After(sunset) {
		return Window{}, false
	}
	nightLen := nextSunrise.Sub(sunset)
	mid := sunset.Add(nightLen / 2)
	half := nightLen / 30
	iv := domain.Interval{Start: mid.Add(-half), End: mid.Add(half)}
	return Window{
		Name: "Nishita", Start: iv.Start, End: iv.End, Interval: iv,
		Inauspicious: false, HighlyFavour: true,
	}, true
}
