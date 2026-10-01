package shadbala

import (
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

// dayStrong / nightStrong for Natonnata.
var dayStrong = map[ephemeris.Body]bool{
	ephemeris.Sun: true, ephemeris.Jupiter: true, ephemeris.Venus: true,
}
var nightStrong = map[ephemeris.Body]bool{
	ephemeris.Moon: true, ephemeris.Mars: true, ephemeris.Saturn: true,
}

// NatonnataVirupa: day birth → day grahas 60 / night 0; night birth inverse; Mercury 60 always.
func NatonnataVirupa(b ephemeris.Body, isDay bool) float64 {
	if b == ephemeris.Mercury {
		return 60
	}
	if isDay {
		if dayStrong[b] {
			return 60
		}
		if nightStrong[b] {
			return 0
		}
	} else {
		if nightStrong[b] {
			return 60
		}
		if dayStrong[b] {
			return 0
		}
	}
	return 30
}

// PakshaVirupa from Moon's elongation from Sun (0–180). Benefics strong in shukla; malefics in krishna.
func PakshaVirupa(b ephemeris.Body, sunLon, moonLon float64) float64 {
	pack := shortestArc(sunLon, moonLon) // 0 at Amavasya, 180 at Purnima
	shukla := pack                       // strength of waxing for benefics
	krishna := 180 - pack
	benefic := b == ephemeris.Moon || b == ephemeris.Mercury || b == ephemeris.Jupiter || b == ephemeris.Venus
	malefic := b == ephemeris.Sun || b == ephemeris.Mars || b == ephemeris.Saturn
	var arc float64
	if benefic {
		arc = shukla
	} else if malefic {
		arc = krishna
	} else {
		arc = 90
	}
	return ClampVirupa(arc / 3)
}

// TribhagaVirupa: day in 3 parts / night in 3; Mercury always 60.
// Lords: day 1 Mercury, 2 Sun, 3 Saturn; night 1 Moon, 2 Venus, 3 Mars (common BPS).
func TribhagaVirupa(b ephemeris.Body, jd, sunrise, sunset, nextSunrise float64) float64 {
	if b == ephemeris.Mercury {
		return 60
	}
	var lord ephemeris.Body
	if jd >= sunrise && jd < sunset {
		span := (sunset - sunrise) / 3
		part := int((jd - sunrise) / span)
		if part > 2 {
			part = 2
		}
		lords := []ephemeris.Body{ephemeris.Mercury, ephemeris.Sun, ephemeris.Saturn}
		lord = lords[part]
	} else {
		nightStart := sunset
		nightEnd := nextSunrise
		if nightEnd <= nightStart {
			nightEnd += 1
		}
		span := (nightEnd - nightStart) / 3
		off := jd - nightStart
		if off < 0 {
			off += 1
		}
		part := int(off / span)
		if part > 2 {
			part = 2
		}
		lords := []ephemeris.Body{ephemeris.Moon, ephemeris.Venus, ephemeris.Mars}
		lord = lords[part]
	}
	if b == lord {
		return 60
	}
	return 0
}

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

func HoraVirupa(b ephemeris.Body, jd, sunrise float64, weekday time.Weekday) float64 {
	elapsed := (jd - sunrise) * 24
	if elapsed < 0 {
		elapsed += 24
	}
	idx := int(math.Mod(elapsed, 24))
	if idx < 0 {
		idx = 0
	}
	if idx > 23 {
		idx = 23
	}
	lord := horaLordAt(weekLords[int(weekday)%7], idx)
	if b == lord {
		return 60
	}
	return 0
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

// AbdaVirupa / MasaVirupa: year and month lords (simplified: weekday of year-start / month-start).
// Abda: lord of weekday of Chaitra Shukla or Gregorian year-start — use birth year's Jan 1 weekday lord → 15.
// Masa: lord of weekday of month-start → 30. (common textbook simplification)
func AbdaVirupa(b ephemeris.Body, birth time.Time) float64 {
	jan1 := time.Date(birth.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	if b == weekLords[int(jan1.Weekday())%7] {
		return 15
	}
	return 0
}

func MasaVirupa(b ephemeris.Body, birth time.Time) float64 {
	ms := time.Date(birth.Year(), birth.Month(), 1, 0, 0, 0, 0, time.UTC)
	if b == weekLords[int(ms.Weekday())%7] {
		return 30
	}
	return 0
}

// AyanaVirupa from declination (degrees): |(23.45 + decl)| × 60/48, clamped to 60.
func AyanaVirupa(b ephemeris.Body, declination float64) float64 {
	_ = b
	x := 23.45 + declination
	if x < 0 {
		x = -x
	}
	return ClampVirupa(x * (60.0 / 48.0))
}

// YuddhaVirupa: if in graha yuddha, victor gets + fraction; loser reduced. Simple: ±15 if war participant.
func YuddhaVirupa(b ephemeris.Body, name string, wars []kundali.War) float64 {
	for _, w := range wars {
		if w.Planet1 != name && w.Planet2 != name {
			continue
		}
		if w.Victor == name {
			return 15
		}
		return -15
	}
	return 0
}

// ComputeKala assembles KalaParts.
func ComputeKala(
	b ephemeris.Body,
	name string,
	isDay bool,
	jd, sunrise, sunset, nextSunrise float64,
	sunLon, moonLon float64,
	declination float64,
	birth time.Time,
	weekday time.Weekday,
	wars []kundali.War,
) KalaParts {
	p := KalaParts{
		Natonnata: NatonnataVirupa(b, isDay),
		Paksha:    PakshaVirupa(b, sunLon, moonLon),
		Tribhaga:  TribhagaVirupa(b, jd, sunrise, sunset, nextSunrise),
		Abda:      AbdaVirupa(b, birth),
		Masa:      MasaVirupa(b, birth),
		Vara:      VaraVirupa(b, weekday),
		Hora:      HoraVirupa(b, jd, sunrise, weekday),
		Ayana:     AyanaVirupa(b, declination),
		Yuddha:    YuddhaVirupa(b, name, wars),
	}
	p.Total = p.Natonnata + p.Paksha + p.Tribhaga + p.Abda + p.Masa + p.Vara + p.Hora + p.Ayana + p.Yuddha
	if p.Total < 0 {
		p.Total = 0
	}
	return p
}
