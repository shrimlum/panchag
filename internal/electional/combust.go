package electional

import (
	"context"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	shukraCombustOrbDeg = 10.0
	guruCombustOrbDeg   = 11.0
)

// AngularSeparation returns the smallest arc in degrees between two ecliptic longitudes.
func AngularSeparation(a, b float64) float64 {
	d := math.Abs(ephemeris.Norm360(a) - ephemeris.Norm360(b))
	if d > 180 {
		d = 360 - d
	}
	return d
}

// IsCombust reports whether planetLon is within orbDeg of sunLon.
func IsCombust(sunLon, planetLon, orbDeg float64) bool {
	return AngularSeparation(sunLon, planetLon) < orbDeg
}

// CombustFlags holds sunrise combust state for electional gates.
type CombustFlags struct {
	Shukra bool
	Guru   bool
}

// CombustAtSunrise checks Venus/Jupiter combustion at local sunrise.
func CombustAtSunrise(
	ctx context.Context,
	eph ephemeris.BodyLongitudes,
	sunrise time.Time,
	loc domain.Location,
	aya ephemeris.Ayanamsa,
) (CombustFlags, error) {
	if eph == nil {
		return CombustFlags{}, nil
	}
	jd := ephemeris.TimeToJulianDay(sunrise.UTC())
	pos, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{
		ephemeris.Sun, ephemeris.Venus, ephemeris.Jupiter,
	})
	if err != nil {
		return CombustFlags{}, err
	}
	var sunLon, venusLon, jupiterLon float64
	for _, p := range pos {
		switch p.Body {
		case ephemeris.Sun:
			sunLon = p.Longitude
		case ephemeris.Venus:
			venusLon = p.Longitude
		case ephemeris.Jupiter:
			jupiterLon = p.Longitude
		}
	}
	return CombustFlags{
		Shukra: IsCombust(sunLon, venusLon, shukraCombustOrbDeg),
		Guru:   IsCombust(sunLon, jupiterLon, guruCombustOrbDeg),
	}, nil
}
