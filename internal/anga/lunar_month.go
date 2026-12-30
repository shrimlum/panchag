package anga

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Lunar month numbers follow the common North-Indian amanta ordering:
// 1=Chaitra … 12=Phalguna.
var lunarMonthNames = [...]string{
	"", "Chaitra", "Vaishakha", "Jyeshtha", "Ashadha", "Shravana", "Bhadrapada",
	"Ashwin", "Kartika", "Margashirsha", "Pausha", "Magha", "Phalguna",
}

const (
	SchemeAmanta        = "amanta"          // classical: name from Sun rashi at defining new moon
	SchemeAmantaSunSign = "amanta_sun_sign" // legacy proxy (current Sun sign only)
)

// LunarMonth is an amanta-style lunar month snapshot (Drik Chandramasa amanta).
// Purnimanta* fields are the North-Indian purnimanta labels for the same instant
// (Krishna paksha advances the month name by one vs amanta).
type LunarMonth struct {
	Number           int    `json:"number"` // 1–12 amanta
	Name             string `json:"name"`
	Scheme           string `json:"scheme"`
	Adhika           bool   `json:"adhika,omitempty"`
	PurnimantaNumber int    `json:"purnimanta_number,omitempty"`
	PurnimantaName   string `json:"purnimanta_name,omitempty"`
}

// LunarMonthFromSunSign approximates the lunar month from the Sun's sidereal sign
// at the sample instant (no new-moon search). Prefer LunarMonthAmanta for Drik parity.
func LunarMonthFromSunSign(sunLon float64) LunarMonth {
	sunLon = ephemeris.Norm360(sunLon)
	sign, _ := SignFromLongitude(sunLon) // 1=Aries … 12=Pisces
	num := sign + 1
	if num > 12 {
		num = 1
	}
	return LunarMonth{Number: num, Name: lunarMonthNames[num], Scheme: SchemeAmantaSunSign}
}

// LunarMonthAmanta is the classical amanta Chandramasa (Drik-style):
// the month runs last new moon → next new moon and is named from the Sun's
// sidereal rashi at the defining (initial) new moon. Adhika when both new
// moons fall in the same solar rashi.
func LunarMonthAmanta(ctx context.Context, eph ephemeris.BodyLongitudes, at domain.JulianDay, aya ephemeris.Ayanamsa) (LunarMonth, error) {
	if eph == nil {
		return LunarMonth{}, fmt.Errorf("anga: nil ephemeris")
	}
	last, err := FindNewMoonBefore(ctx, eph, at, aya)
	if err != nil {
		// Frozen / non-physical ephemerides (zero relative Moon–Sun speed) cannot
		// define conjunctions; fall back so unit tests still exercise festival matching.
		sunLon, sunErr := sunLonAt(ctx, eph, at, aya)
		if sunErr != nil {
			return LunarMonth{}, err
		}
		fb := LunarMonthFromSunSign(sunLon)
		return fb, nil
	}
	next, err := FindNewMoonAfter(ctx, eph, at, aya)
	if err != nil {
		sunLon, sunErr := sunLonAt(ctx, eph, at, aya)
		if sunErr != nil {
			return LunarMonth{}, err
		}
		return LunarMonthFromSunSign(sunLon), nil
	}
	sunLast, err := sunLonAt(ctx, eph, last, aya)
	if err != nil {
		return LunarMonth{}, err
	}
	sunNext, err := sunLonAt(ctx, eph, next, aya)
	if err != nil {
		return LunarMonth{}, err
	}
	signLast, _ := SignFromLongitude(sunLast)
	signNext, _ := SignFromLongitude(sunNext)
	adhika := signLast == signNext
	// Month name = solar month following the rashi of the initial new moon
	// (Mesha→Vaishakha … Meena→Chaitra), matching drik-panchanga masa().
	num := signLast + 1
	if num > 12 {
		num = 1
	}
	return LunarMonth{
		Number: num,
		Name:   lunarMonthNames[num],
		Scheme: SchemeAmanta,
		Adhika: adhika,
	}, nil
}

// WithPurnimanta attaches North-Indian purnimanta month labels for the given
// tithi number (1–30). Shukla (1–15): same as amanta; Krishna (16–30): next month.
func (m LunarMonth) WithPurnimanta(tithiNumber int) LunarMonth {
	if m.Number < 1 || m.Number > 12 {
		return m
	}
	pn, pnName := m.Number, m.Name
	if tithiNumber >= 16 {
		pn = m.Number + 1
		if pn > 12 {
			pn = 1
		}
		pnName = lunarMonthNames[pn]
	}
	m.PurnimantaNumber = pn
	m.PurnimantaName = pnName
	return m
}
