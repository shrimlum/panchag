// Package shadbala computes a classical-shaped six-fold planetary strength (first-pass).
// Values are reported in rupas (60 virupas = 1 rupa). Full BPS shadbala refinements
// (uchcha/kendradi/oja-yugma subtleties, full drik, hora/masa) can replace components later.
package shadbala

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/dignity"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

const virupaPerRupa = 60.0

// Components is the six balas for one graha (rupas).
type Components struct {
	Sthana    float64 `json:"sthana"`
	Dig       float64 `json:"dig"`
	Kala      float64 `json:"kala"`
	Cheshta   float64 `json:"cheshta"`
	Naisargika float64 `json:"naisargika"`
	Drik      float64 `json:"drik"`
	Total     float64 `json:"total"`
}

// PlanetStrength is shadbala for one body.
type PlanetStrength struct {
	Planet     string     `json:"planet"`
	Components Components `json:"components"`
	Required   float64    `json:"required_rupas"`
	IsStrong   bool       `json:"is_strong"`
}

// Result is chart-level shadbala.
type Result struct {
	BirthTime time.Time         `json:"birth_time"`
	LagnaSign string            `json:"lagna_sign"`
	IsDay     bool              `json:"is_day_birth"`
	Planets   []PlanetStrength  `json:"planets"`
	Note      string            `json:"note"`
}

// ChartCaster casts a janma kundali (injected for DIP / tests).
type ChartCaster interface {
	Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error)
}

// Service computes shadbala from ephemeris.
type Service struct {
	Eph    ephemeris.Ephemeris
	Charts ChartCaster // required; typically *kundali.Service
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

// Classical required strength (rupas) thresholds.
var required = map[ephemeris.Body]float64{
	ephemeris.Sun: 6.5, ephemeris.Moon: 6.0, ephemeris.Mars: 5.0,
	ephemeris.Mercury: 7.0, ephemeris.Jupiter: 6.5, ephemeris.Venus: 5.5,
	ephemeris.Saturn: 5.0,
}

var naisargikaVirupa = map[ephemeris.Body]float64{
	ephemeris.Sun: 60, ephemeris.Moon: 51.43, ephemeris.Mars: 17.14,
	ephemeris.Mercury: 25.71, ephemeris.Jupiter: 34.28, ephemeris.Venus: 42.85,
	ephemeris.Saturn: 8.57,
}

// Digbala peaks in house: Sun/Mars 10, Moon/Venus 4, Mercury/Jupiter 7, Saturn 1.
var digPeakHouse = map[ephemeris.Body]int{
	ephemeris.Sun: 10, ephemeris.Mars: 10,
	ephemeris.Moon: 4, ephemeris.Venus: 4,
	ephemeris.Mercury: 7, ephemeris.Jupiter: 7,
	ephemeris.Saturn: 1,
}

// Compute builds shadbala for a birth chart.
func (s *Service) Compute(ctx context.Context, req Request) (*Result, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("shadbala: nil ephemeris")
	}
	if s.Charts == nil {
		return nil, fmt.Errorf("shadbala: nil chart caster")
	}
	chart, err := s.Charts.Cast(ctx, kundali.Request{
		Location: req.Location, BirthTime: req.BirthTime, Ayanamsa: req.Ayanamsa,
	})
	if err != nil {
		return nil, err
	}
	jd := ephemeris.TimeToJulianDay(req.BirthTime.UTC())
	sunrise, err1 := s.Eph.Sunrise(ctx, req.Location, jd-0.5)
	sunset, err2 := s.Eph.Sunset(ctx, req.Location, jd-0.5)
	isDay := true
	if err1 == nil && err2 == nil {
		isDay = jd >= sunrise && jd < sunset
	}

	posBy := map[string]kundali.PlanetInChart{}
	for _, p := range chart.Planets {
		posBy[p.Name] = p
	}
	lagnaSign, _ := anga.SignFromLongitude(chart.Lagna)

	out := &Result{
		BirthTime: req.BirthTime.UTC(),
		LagnaSign: chart.LagnaSign,
		IsDay:     isDay,
		Note:      "Shadbala first-pass on Ascendant-port lagna (virupa-scaled components; not full BPS uchcha/kala/drik).",
	}
	for _, b := range shadbalaBodies {
		name := anga.BodyName(b)
		p := posBy[name]
		degInSign := math.Mod(p.Longitude, 30)
		c := Components{
			Sthana:     sthanaRupas(b, p.SignNumber, p.House, degInSign),
			Dig:        digRupas(b, p.House),
			Kala:       kalaRupas(b, isDay, p.Retrograde),
			Cheshta:    cheshtaRupas(b, p.Speed, p.Retrograde),
			Naisargika: naisargikaVirupa[b] / virupaPerRupa,
			Drik:       drikRupas(b, posBy, lagnaSign),
		}
		c.Total = c.Sthana + c.Dig + c.Kala + c.Cheshta + c.Naisargika + c.Drik
		reqd := required[b]
		out.Planets = append(out.Planets, PlanetStrength{
			Planet: name, Components: c, Required: reqd, IsStrong: c.Total >= reqd,
		})
	}
	return out, nil
}

func sthanaRupas(b ephemeris.Body, sign, house int, degInSign float64) float64 {
	dig := dignity.Of(b, sign)
	base := 0.0
	switch dig {
	case dignity.Exalted:
		// Light uchcha improvement: stronger deeper into the exaltation sign (0.75–1.0).
		if degInSign < 0 {
			degInSign = 0
		}
		if degInSign > 30 {
			degInSign = 30
		}
		base = 0.75 + 0.25*(degInSign/30.0)
	case dignity.Own:
		base = 0.75
	case dignity.Friendly:
		base = 0.5
	case dignity.Neutral:
		base = 0.375
	case dignity.Enemy:
		base = 0.25
	case dignity.Debilitated:
		base = 0.0
	}
	switch house {
	case 1, 4, 7, 10:
		base += 0.5
	case 2, 5, 8, 11:
		base += 0.25
	}
	return base
}

func digRupas(b ephemeris.Body, house int) float64 {
	peak := digPeakHouse[b]
	// Full digbala at peak; zero 7 houses away; linear in between.
	d := absInt(house - peak)
	if d > 6 {
		d = 12 - d
	}
	return math.Max(0, 1.0-float64(d)/6.0) // 0–1 rupa scale (simplified from 60 virupa)
}

func kalaRupas(b ephemeris.Body, isDay, retro bool) float64 {
	// Day strong: Sun, Jupiter, Venus; Night: Moon, Mars, Saturn; Mercury always mid.
	dayStrong := map[ephemeris.Body]bool{
		ephemeris.Sun: true, ephemeris.Jupiter: true, ephemeris.Venus: true,
	}
	nightStrong := map[ephemeris.Body]bool{
		ephemeris.Moon: true, ephemeris.Mars: true, ephemeris.Saturn: true,
	}
	pts := 0.3
	if b == ephemeris.Mercury {
		pts = 0.5
	} else if isDay && dayStrong[b] {
		pts = 0.6
	} else if !isDay && nightStrong[b] {
		pts = 0.6
	} else if isDay && nightStrong[b] {
		pts = 0.2
	} else if !isDay && dayStrong[b] {
		pts = 0.2
	}
	_ = retro
	return pts
}

func cheshtaRupas(b ephemeris.Body, speed float64, retro bool) float64 {
	if b == ephemeris.Sun || b == ephemeris.Moon {
		return 0.3 // luminaries: mid cheshta placeholder
	}
	if retro {
		return 0.6
	}
	spd := math.Abs(speed)
	if spd < 0.05 {
		return 0.5 // stationary-ish
	}
	if spd > 1.0 {
		return 0.4
	}
	return 0.25
}

func drikRupas(b ephemeris.Body, posBy map[string]kundali.PlanetInChart, lagnaSign int) float64 {
	_ = lagnaSign
	me := posBy[anga.BodyName(b)]
	// Benefic aspects add, malefic subtract (simplified 7th aspect only).
	benefic := map[string]bool{"Jupiter": true, "Venus": true, "Mercury": true, "Moon": true}
	malefic := map[string]bool{"Saturn": true, "Mars": true, "Sun": true}
	score := 0.0
	for name, p := range posBy {
		if name == me.Name || name == "Rahu" || name == "Ketu" {
			continue
		}
		houseDiff := ((p.House - me.House + 12) % 12) + 1
		if houseDiff != 7 {
			continue
		}
		if benefic[name] {
			score += 0.15
		}
		if malefic[name] {
			score -= 0.1
		}
	}
	return math.Max(0, math.Min(0.5, score+0.2))
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
