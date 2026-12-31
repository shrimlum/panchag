package shadbala

import (
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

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
