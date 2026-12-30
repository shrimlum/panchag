package rashifal

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// PlanetPos is a transit planet snapshot for JSON.
type PlanetPos struct {
	Body  string  `json:"body"`
	Rashi int     `json:"rashi"`
	Name  string  `json:"name_en"`
	Lon   float64 `json:"longitude"`
}

// TransitSnapshot is shared transit context at the evaluation (or mid-period) sunrise.
type TransitSnapshot struct {
	MoonRashi     int         `json:"moon_rashi"`
	MoonNameEN    string      `json:"moon_name_en"`
	MoonNameNE    string      `json:"moon_name_ne"`
	MoonNakshatra int         `json:"moon_nakshatra"`
	MoonNakName   string      `json:"moon_nakshatra_name"`
	Planets       []PlanetPos `json:"planets"`
}

var scanBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mercury, ephemeris.Venus,
	ephemeris.Mars, ephemeris.Jupiter, ephemeris.Saturn, ephemeris.Rahu, ephemeris.Ketu,
}

func (s *Service) snapshotAtSunrise(
	ctx context.Context,
	loc domain.Location,
	day civilDate,
	aya ephemeris.Ayanamsa,
) (PlanetRashis, TransitSnapshot, time.Time, error) {
	tz := loc.Timezone
	if tz == "" {
		tz = "UTC"
	}
	dayStart, err := ephemeris.CivilDateStartJD(day.Year, int(day.Month), day.Day, tz)
	if err != nil {
		return PlanetRashis{}, TransitSnapshot{}, time.Time{}, err
	}
	sunriseJD, err := s.Eph.Sunrise(ctx, loc, dayStart)
	if err != nil {
		return PlanetRashis{}, TransitSnapshot{}, time.Time{}, fmt.Errorf("sunrise: %w", err)
	}
	sunrise := ephemeris.JulianDayToTime(sunriseJD)
	pos, err := s.Eph.Positions(ctx, sunriseJD, aya, scanBodies)
	if err != nil {
		return PlanetRashis{}, TransitSnapshot{}, time.Time{}, err
	}

	byBody := map[ephemeris.Body]ephemeris.Position{}
	for _, p := range pos {
		byBody[p.Body] = p
	}
	rashiOf := func(b ephemeris.Body) int {
		p, ok := byBody[b]
		if !ok {
			return 0
		}
		return muhurta.RashiNumberFromLon(p.Longitude)
	}
	rashis := PlanetRashis{
		Sun: rashiOf(ephemeris.Sun), Moon: rashiOf(ephemeris.Moon),
		Mercury: rashiOf(ephemeris.Mercury), Venus: rashiOf(ephemeris.Venus),
		Mars: rashiOf(ephemeris.Mars), Jupiter: rashiOf(ephemeris.Jupiter),
		Saturn: rashiOf(ephemeris.Saturn), Rahu: rashiOf(ephemeris.Rahu),
		Ketu: rashiOf(ephemeris.Ketu),
	}
	if rashis.Ketu == 0 && rashis.Rahu > 0 {
		rashis.Ketu = ((rashis.Rahu - 1 + 6) % 12) + 1
	}

	moonLon := 0.0
	if p, ok := byBody[ephemeris.Moon]; ok {
		moonLon = p.Longitude
	}
	_, nak, _, _ := anga.FromLongitudes(0, moonLon)

	planets := make([]PlanetPos, 0, len(scanBodies))
	for _, b := range scanBodies {
		p, ok := byBody[b]
		if !ok {
			continue
		}
		rn := muhurta.RashiNumberFromLon(p.Longitude)
		planets = append(planets, PlanetPos{
			Body:  bodyName(b),
			Rashi: rn,
			Name:  sankranti.RashiNameEN(rn),
			Lon:   p.Longitude,
		})
	}

	transit := TransitSnapshot{
		MoonRashi:     rashis.Moon,
		MoonNameEN:    sankranti.RashiNameEN(rashis.Moon),
		MoonNameNE:    sankranti.RashiNameNE(rashis.Moon),
		MoonNakshatra: nak.Number,
		MoonNakName:   nak.Name,
		Planets:       planets,
	}
	return rashis, transit, sunrise, nil
}

func bodyName(b ephemeris.Body) string {
	switch b {
	case ephemeris.Sun:
		return "sun"
	case ephemeris.Moon:
		return "moon"
	case ephemeris.Mercury:
		return "mercury"
	case ephemeris.Venus:
		return "venus"
	case ephemeris.Mars:
		return "mars"
	case ephemeris.Jupiter:
		return "jupiter"
	case ephemeris.Saturn:
		return "saturn"
	case ephemeris.Rahu:
		return "rahu"
	case ephemeris.Ketu:
		return "ketu"
	default:
		return "unknown"
	}
}
