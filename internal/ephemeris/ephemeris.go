// Package ephemeris defines astronomy ports; Swiss Ephemeris lives in package swe.
package ephemeris

import (
	"context"

	"github.com/shrimlum/panchang/internal/domain"
)

// Ayanamsa identifies a sidereal ayanamsa mode.
type Ayanamsa int

const (
	AyanamsaLahiri Ayanamsa = iota
	AyanamsaRaman
	AyanamsaKrishnamurti
	AyanamsaTrueChitra
)

func (a Ayanamsa) String() string {
	switch a {
	case AyanamsaLahiri:
		return "lahiri"
	case AyanamsaRaman:
		return "raman"
	case AyanamsaKrishnamurti:
		return "krishnamurti"
	case AyanamsaTrueChitra:
		return "true_chitra"
	default:
		return "unknown"
	}
}

// ParseAyanamsa maps a query string to an ayanamsa mode.
func ParseAyanamsa(s string) (Ayanamsa, error) {
	switch s {
	case "", "lahiri":
		return AyanamsaLahiri, nil
	case "raman":
		return AyanamsaRaman, nil
	case "krishnamurti", "kp":
		return AyanamsaKrishnamurti, nil
	case "true_chitra", "chitra":
		return AyanamsaTrueChitra, nil
	default:
		return 0, domain.ErrUnsupportedAyanamsa
	}
}

// Body identifies a graha / luminary.
type Body int

const (
	Sun Body = iota
	Moon
	Mercury
	Venus
	Mars
	Jupiter
	Saturn
	Rahu // mean north node unless adapter documents otherwise
	Ketu
)

// Position is a sidereal ecliptic longitude snapshot.
type Position struct {
	Body       Body
	Longitude  float64 // degrees 0–360 sidereal
	Speed      float64 // degrees per day (signed)
	Retrograde bool
}

// BodyLongitudes provides sidereal longitudes for grahas.
type BodyLongitudes interface {
	// Positions returns sidereal positions at jd (UTC scale) for the given ayanamsa.
	Positions(ctx context.Context, jd domain.JulianDay, aya Ayanamsa, bodies []Body) ([]Position, error)
}

// AyanamsaProvider returns the ayanamsa offset in degrees at a Julian day.
type AyanamsaProvider interface {
	AyanamsaDegrees(ctx context.Context, jd domain.JulianDay, aya Ayanamsa) (float64, error)
}

// RiseSetter computes local rise/set events.
type RiseSetter interface {
	// Sunrise returns the next sunrise at or after the civil date start for loc.
	Sunrise(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error)
	Sunset(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error)
	// Moonrise returns the next moonrise at or after after.
	Moonrise(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error)
	// Moonset returns the next moonset at or after after.
	Moonset(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error)
}

// AscendantProvider returns the sidereal ascendant (lagna) longitude.
type AscendantProvider interface {
	// Ascendant returns sidereal ASC degrees 0–360 for loc at jd under aya.
	Ascendant(ctx context.Context, jd domain.JulianDay, loc domain.Location, aya Ayanamsa) (float64, error)
}

// ChartAngles holds sidereal Ascendant and Midheaven (MC).
type ChartAngles struct {
	Asc float64 // degrees 0–360
	MC  float64 // degrees 0–360
}

// AnglesProvider returns Asc and MC for Digbala and related calculations.
type AnglesProvider interface {
	Angles(ctx context.Context, jd domain.JulianDay, loc domain.Location, aya Ayanamsa) (ChartAngles, error)
}

// Ephemeris aggregates astronomy ports used by application services.
type Ephemeris interface {
	BodyLongitudes
	AyanamsaProvider
	RiseSetter
	AscendantProvider
	AnglesProvider
	// Close releases native resources.
	Close() error
}

// Clock abstracts "now" for tests.
type Clock interface {
	NowJD() domain.JulianDay
}
