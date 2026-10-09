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
// Plateau form kept for formula pins; ComputeKala uses NatonnataVirupaAt.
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

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// dayWeightAt returns 1 during daytime, 0 at night, with linear blend over ±1 muhurta at rise/set.
func dayWeightAt(jd, sunrise, sunset, nextSunrise float64) float64 {
	muhurta := 24.0 / (24 * 60) // 24 minutes in JD days
	if sunset <= sunrise {
		sunset += 1
	}
	nightEnd := nextSunrise
	if nightEnd <= sunset {
		nightEnd += 1
	}
	for jd < sunrise-muhurta {
		jd += 1
	}
	for jd >= sunrise-muhurta+1 {
		jd -= 1
	}
	ramp := func(from, to, x float64) float64 {
		if to == from {
			return 0
		}
		return clamp01((x - from) / (to - from))
	}
	if jd < sunrise+muhurta {
		return ramp(sunrise-muhurta, sunrise+muhurta, jd)
	}
	if jd <= sunset-muhurta {
		return 1
	}
	if jd < sunset+muhurta {
		return 1 - ramp(sunset-muhurta, sunset+muhurta, jd)
	}
	if jd <= nightEnd-muhurta {
		return 0
	}
	return ramp(nightEnd-muhurta, nightEnd+muhurta, jd)
}

// NatonnataVirupaAt: continuous Natonnata from distance-to-noon day weight; Mercury always 60.
// Day planets get 60×w, night planets 60×(1−w), with w = (12 − |hours from local noon|) / 12.
func NatonnataVirupaAt(b ephemeris.Body, jd, sunrise, sunset, nextSunrise float64) float64 {
	if b == ephemeris.Mercury {
		return 60
	}
	_ = nextSunrise
	w := noonDayWeight(jd, sunrise, sunset)
	if dayStrong[b] {
		return 60 * w
	}
	if nightStrong[b] {
		return 60 * (1 - w)
	}
	return 30
}

// noonDayWeight peaks at 1 at local solar noon (midpoint of sunrise–sunset) and falls to 0 at ±12h.
func noonDayWeight(jd, sunrise, sunset float64) float64 {
	if sunset <= sunrise {
		sunset += 1
	}
	noon := (sunrise + sunset) / 2
	dh := math.Abs(jd-noon) * 24
	if dh > 12 {
		dh = 12
	}
	return (12 - dh) / 12
}

// PakshaVirupa from Moon's elongation from Sun (0–180). Benefics strong in shukla; malefics in krishna.
func PakshaVirupa(b ephemeris.Body, sunLon, moonLon float64) float64 {
	return PakshaVirupaExt(b, sunLon, moonLon, false)
}

// PakshaVirupaExt allows Mercury-retro malefic Paksha scoring. Returns single (undoubled) virupa.
func PakshaVirupaExt(b ephemeris.Body, sunLon, moonLon float64, mercuryRetro bool) float64 {
	pack := shortestArc(sunLon, moonLon) // 0 at Amavasya, 180 at Purnima
	shukla := pack
	krishna := 180 - pack
	benefic := b == ephemeris.Moon || b == ephemeris.Jupiter || b == ephemeris.Venus ||
		(b == ephemeris.Mercury && !mercuryRetro)
	malefic := b == ephemeris.Sun || b == ephemeris.Mars || b == ephemeris.Saturn ||
		(b == ephemeris.Mercury && mercuryRetro)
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

// TribhagaVirupa: day in 3 parts / night in 3.
// Lords: day 1 Mercury, 2 Sun, 3 Saturn; night 1 Moon, 2 Venus, 3 Mars.
// Jupiter always receives 60 (Drik/north-Indian school; Mercury is not always-on).
func TribhagaVirupa(b ephemeris.Body, jd, sunrise, sunset, nextSunrise float64) float64 {
	if b == ephemeris.Jupiter {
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

// AyanaVirupa from equatorial declination (degrees).
// Base measure is (24 + decl); if that falls in the weak half (<15), use the
// supplement 48−x (= 24−decl), matching Drik for deep southern declinations
// (Moon/Saturn). Sun uses double scale (60/24) and is left unclamped.
func AyanaVirupa(b ephemeris.Body, declination float64) float64 {
	x := 24 + declination
	if x < 0 {
		x = -x
	}
	if x < 15 {
		x = 48 - x
	}
	scale := 60.0 / 48.0
	if b == ephemeris.Sun {
		scale = 60.0 / 24.0
	}
	return x * scale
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

// KalaLords holds optional Abda/Masa overrides; zero UseSankranti → Gregorian Jan1/month-start (Drik).
type KalaLords struct {
	AbdaWeekday  time.Weekday
	MasaWeekday  time.Weekday
	UseSankranti bool
	MercuryRetro bool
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
	lords KalaLords,
	wars []kundali.War,
) KalaParts {
	_ = isDay // retained for API compatibility; Natonnata uses noon day weight.
	abda := AbdaVirupa(b, birth)
	masa := MasaVirupa(b, birth)
	if lords.UseSankranti {
		abda = AbdaVirupaFromLord(b, lords.AbdaWeekday)
		masa = MasaVirupaFromLord(b, lords.MasaWeekday)
	}
	paksha := PakshaVirupaExt(b, sunLon, moonLon, lords.MercuryRetro)
	if b == ephemeris.Moon {
		paksha *= 2 // Drik: Moon Paksha contributes double inside Kala
	}
	p := KalaParts{
		Natonnata: NatonnataVirupaAt(b, jd, sunrise, sunset, nextSunrise),
		Paksha:    paksha,
		Tribhaga:  TribhagaVirupa(b, jd, sunrise, sunset, nextSunrise),
		Abda:      abda,
		Masa:      masa,
		Vara:      VaraVirupa(b, weekday),
		Hora:      HoraVirupa(b, jd, sunrise, sunset, nextSunrise, weekday),
		Ayana:     AyanaVirupa(b, declination),
		Yuddha:    YuddhaVirupa(b, name, wars),
	}
	p.Total = p.Natonnata + p.Paksha + p.Tribhaga + p.Abda + p.Masa + p.Vara + p.Hora + p.Ayana + p.Yuddha
	if p.Total < 0 {
		p.Total = 0
	}
	return p
}
