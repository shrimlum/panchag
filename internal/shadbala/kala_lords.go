package shadbala

import (
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

var weekLords = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn,
}

// VaraVirupa: weekday lord gets 45 (¾ rupa).
func VaraVirupa(b ephemeris.Body, weekday time.Weekday) float64 {
	lord := weekLords[int(weekday)%7]
	if b == lord {
		return 45
	}
	return 0
}

// HoraVirupa uses unequal horas: 12 day parts sunrise→sunset, 12 night sunset→next sunrise.
func HoraVirupa(b ephemeris.Body, jd, sunrise, sunset, nextSunrise float64, weekday time.Weekday) float64 {
	idx := horaIndexUnequal(jd, sunrise, sunset, nextSunrise)
	lord := horaLordAt(weekLords[int(weekday)%7], idx)
	if b == lord {
		return 60
	}
	return 0
}

func horaIndexUnequal(jd, sunrise, sunset, nextSunrise float64) int {
	if sunset <= sunrise {
		sunset += 1
	}
	nightEnd := nextSunrise
	for nightEnd <= sunset {
		nightEnd += 1
	}
	for jd < sunrise {
		jd += 1
	}
	for jd >= sunrise+1 {
		jd -= 1
	}
	if jd < sunset {
		span := (sunset - sunrise) / 12
		if span <= 0 {
			return 0
		}
		idx := int((jd - sunrise) / span)
		if idx < 0 {
			idx = 0
		}
		if idx > 11 {
			idx = 11
		}
		return idx
	}
	span := (nightEnd - sunset) / 12
	if span <= 0 {
		return 12
	}
	idx := 12 + int((jd-sunset)/span)
	if idx < 12 {
		idx = 12
	}
	if idx > 23 {
		idx = 23
	}
	return idx
}

func horaLordAt(dayLord ephemeris.Body, horaIndex int) ephemeris.Body {
	order := []ephemeris.Body{
		ephemeris.Saturn, ephemeris.Jupiter, ephemeris.Mars, ephemeris.Sun,
		ephemeris.Venus, ephemeris.Mercury, ephemeris.Moon,
	}
	start := 0
	for i, x := range order {
		if x == dayLord {
			start = i
			break
		}
	}
	return order[(start+horaIndex)%7]
}

// AbdaVirupaFromLord: year lord (Mesha-sankranti weekday) → 15 virupa.
func AbdaVirupaFromLord(b ephemeris.Body, sankrantiWeekday time.Weekday) float64 {
	if b == weekLords[int(sankrantiWeekday)%7] {
		return 15
	}
	return 0
}

// MasaVirupaFromLord: month lord (current saura-month sankranti weekday) → 30 virupa.
func MasaVirupaFromLord(b ephemeris.Body, sankrantiWeekday time.Weekday) float64 {
	if b == weekLords[int(sankrantiWeekday)%7] {
		return 30
	}
	return 0
}

// AbdaVirupa / MasaVirupa: Drik uses weekday lords of Gregorian year-start / month-start.
func AbdaVirupa(b ephemeris.Body, birth time.Time) float64 {
	jan1 := time.Date(birth.Year(), 1, 1, 0, 0, 0, 0, birth.Location())
	return AbdaVirupaFromLord(b, jan1.Weekday())
}

func MasaVirupa(b ephemeris.Body, birth time.Time) float64 {
	ms := time.Date(birth.Year(), birth.Month(), 1, 0, 0, 0, 0, birth.Location())
	return MasaVirupaFromLord(b, ms.Weekday())
}
