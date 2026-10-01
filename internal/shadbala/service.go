package shadbala

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/varga"
)

// ChartCaster casts a janma kundali (injected for DIP / tests).
type ChartCaster interface {
	Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error)
}

// Service computes BPS shadbala + bhava bala.
type Service struct {
	Eph    ephemeris.Ephemeris
	Charts ChartCaster
}

// Request mirrors kundali birth input.
type Request struct {
	Location  domain.Location
	BirthTime time.Time
	Ayanamsa  ephemeris.Ayanamsa
}

var shadbalaBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn,
}

// Classical required strength (rupas / virupas).
var requiredRupa = map[ephemeris.Body]float64{
	ephemeris.Sun: 6.5, ephemeris.Moon: 6.0, ephemeris.Mars: 5.0,
	ephemeris.Mercury: 7.0, ephemeris.Jupiter: 6.5, ephemeris.Venus: 5.5,
	ephemeris.Saturn: 5.0,
}

// Compute builds BPS-grade shadbala and bhava bala for a birth chart.
func (s *Service) Compute(ctx context.Context, req Request) (*Result, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("shadbala: nil ephemeris")
	}
	if s.Charts == nil {
		return nil, fmt.Errorf("shadbala: nil chart caster")
	}
	chart, err := s.Charts.Cast(ctx, kundali.Request{
		Location: req.Location, BirthTime: req.BirthTime, Ayanamsa: req.Ayanamsa,
		IncludeVargas: true,
	})
	if err != nil {
		return nil, err
	}
	jd := float64(ephemeris.TimeToJulianDay(req.BirthTime.UTC()))
	sunriseJD, err1 := s.Eph.Sunrise(ctx, req.Location, ephemeris.TimeToJulianDay(req.BirthTime.UTC())-0.5)
	sunsetJD, err2 := s.Eph.Sunset(ctx, req.Location, ephemeris.TimeToJulianDay(req.BirthTime.UTC())-0.5)
	isDay := true
	var sunrise, sunset, nextSunrise float64
	if err1 == nil && err2 == nil {
		sunrise = float64(sunriseJD)
		sunset = float64(sunsetJD)
		isDay = jd >= sunrise && jd < sunset
		ns, err3 := s.Eph.Sunrise(ctx, req.Location, sunsetJD)
		if err3 == nil {
			nextSunrise = float64(ns)
		} else {
			nextSunrise = sunrise + 1
		}
	} else {
		sunrise, sunset, nextSunrise = jd-0.25, jd+0.25, jd+0.75
	}

	ayaDeg, _ := s.Eph.AyanamsaDegrees(ctx, ephemeris.TimeToJulianDay(req.BirthTime.UTC()), req.Ayanamsa)

	posBy := map[string]kundali.PlanetInChart{}
	houseBy := map[string]int{}
	for _, p := range chart.Planets {
		posBy[p.Name] = p
		houseBy[p.Name] = p.House
	}
	lagnaSign, _ := anga.SignFromLongitude(chart.Lagna)
	sunLon := posBy["Sun"].Longitude
	moonLon := posBy["Moon"].Longitude

	locTZ := time.UTC
	if req.Location.Timezone != "" {
		if z, err := time.LoadLocation(req.Location.Timezone); err == nil {
			locTZ = z
		}
	}
	localBirth := req.BirthTime.In(locTZ)
	weekday := localBirth.Weekday()

	// Twilight: within 24 min of sunrise/sunset (approx 1 muhurta).
	isTwilight := false
	if err1 == nil && err2 == nil {
		muhurta := 24.0 / (24 * 60) // 24 minutes in JD days ≈ 0.0167
		isTwilight = math.Abs(jd-sunrise) < muhurta || math.Abs(jd-sunset) < muhurta
	}

	vargas := chart.Vargas
	if vargas == nil {
		vargas = map[string][]varga.Placement{}
	}

	out := &Result{
		BirthTime: req.BirthTime.UTC(),
		LagnaSign: chart.LagnaSign,
		IsDay:     isDay,
		Note:      "BPS/BPHS Ch.27 Shadbala + Bhava Bala (virupa nested parts; Whole Sign houses).",
	}
	totals := map[string]float64{}
	for _, b := range shadbalaBodies {
		name := anga.BodyName(b)
		p := posBy[name]
		navSign := p.SignNumber
		for _, pl := range vargas["D9"] {
			if pl.Body == name {
				navSign = pl.SignNumber
				break
			}
		}
		tropLon := norm360(p.Longitude + ayaDeg)
		decl := DeclinationApprox(tropLon, 23.45)

		sthana := ComputeSthana(b, name, p.Longitude, p.SignNumber, p.House, navSign, vargas, houseBy)
		dig := DigVirupa(b, p.Longitude, chart.Lagna)
		kala := ComputeKala(b, name, isDay, jd, sunrise, sunset, nextSunrise,
			sunLon, moonLon, decl, localBirth, weekday, chart.Wars)
		cheshta := CheshtaVirupa(b, p.Longitude, sunLon, p.Speed, p.Retrograde, kala.Ayana, kala.Paksha)
		nais := NaisargikaVirupa(b)
		drik := DrikVirupa(b, posBy)

		c := Components{
			Sthana:       sthana.Total,
			Dig:          dig,
			Kala:         kala.Total,
			Cheshta:      cheshta,
			Naisargika:   nais,
			Drik:         drik,
			SthanaParts:  sthana,
			DigParts:     DigParts{Total: dig},
			KalaParts:    kala,
			CheshtaParts: CheshtaParts{Total: cheshta},
			DrikParts:    DrikParts{Total: drik},
		}
		c.Total = c.Sthana + c.Dig + c.Kala + c.Cheshta + c.Naisargika + c.Drik
		if c.Total < 0 {
			c.Total = 0
		}
		c.TotalRupa = ToRupa(c.Total)
		reqR := requiredRupa[b]
		totals[name] = c.Total
		out.Planets = append(out.Planets, PlanetStrength{
			Planet:         name,
			Components:     c,
			RequiredRupa:   reqR,
			RequiredVirupa: reqR * virupaPerRupa,
			IsStrong:       c.TotalRupa >= reqR,
		})
	}
	out.Bhavas = ComputeBhava(chart.Lagna, lagnaSign, isDay, isTwilight, posBy, totals)
	return out, nil
}
