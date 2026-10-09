package shadbala

import (
	"github.com/shrimlum/panchang/internal/dignity"
	"github.com/shrimlum/panchang/internal/kundali"
)

// Sign rise class for Seershodaya add (+15 virupa).
// Dual (Ubhayodaya): Gemini, Virgo, Sagittarius, Pisces.
// Seershodaya (Śīrṣodaya): Leo, Libra, Scorpio, Aquarius (+ Gemini/Virgo when not twilight-only).
// Prishtodaya: Aries, Taurus, Cancer, Capricorn (+ Sag when not dual-twilight).
func riseClass(sign int) string {
	switch sign {
	case 3, 6, 9, 12:
		return "dual"
	case 1, 2, 4, 10:
		return "prishta"
	default:
		return "seersha" // 5,7,8,11 and leftovers
	}
}

// SeershodayaVirupa: +15 for Seershodaya signs by day, Prishtodaya by night, Dual at twilight.
func SeershodayaVirupa(houseSign int, isDay bool, isTwilight bool) float64 {
	cls := riseClass(houseSign)
	if isTwilight && cls == "dual" {
		return 15
	}
	if isDay && cls == "seersha" {
		return 15
	}
	if !isDay && !isTwilight && cls == "prishta" {
		return 15
	}
	return 0
}

func occupantVirupa(posBy map[string]kundali.PlanetInChart, house int) float64 {
	v := 0.0
	for name, p := range posBy {
		if p.House != house {
			continue
		}
		switch name {
		case "Jupiter", "Mercury":
			v += 60
		case "Sun", "Mars", "Saturn":
			v -= 60
		}
	}
	return v
}

// ComputeBhava builds 12 BhavaStrength rows.
func ComputeBhava(
	lagnaLon float64,
	lagnaSign int,
	isDay bool,
	isTwilight bool,
	posBy map[string]kundali.PlanetInChart,
	grahaTotalVirupa map[string]float64,
) []BhavaStrength {
	out := make([]BhavaStrength, 0, 12)
	for h := 1; h <= 12; h++ {
		houseSign := ((lagnaSign - 1 + h - 1) % 12) + 1
		lord := dignity.SignLord(houseSign)
		lordName := bodyName(lord)
		parts := BhavaParts{
			Dig:         DigVirupaBhava(lagnaLon, h),
			Lord:        grahaTotalVirupa[lordName],
			Occupants:   occupantVirupa(posBy, h),
			Aspects:     AspectOnBhavaVirupa(h, lagnaLon, posBy),
			Seershodaya: SeershodayaVirupa(houseSign, isDay, isTwilight),
		}
		parts.Total = parts.Dig + parts.Lord + parts.Occupants + parts.Aspects + parts.Seershodaya
		if parts.Total < 0 {
			parts.Total = 0
		}
		parts.TotalRupa = ToRupa(parts.Total)
		out = append(out, BhavaStrength{House: h, Parts: parts})
	}
	return out
}
