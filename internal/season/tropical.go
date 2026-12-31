package season

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// siderealSun is the narrow ephemeris surface needed for tropical reconstruction.
type siderealSun interface {
	Positions(ctx context.Context, jd domain.JulianDay, aya ephemeris.Ayanamsa, bodies []ephemeris.Body) ([]ephemeris.Position, error)
	AyanamsaDegrees(ctx context.Context, jd domain.JulianDay, aya ephemeris.Ayanamsa) (float64, error)
}

// EphTropicalSun adapts sidereal Sun + ayanamsa into tropical longitude.
// Tropical ≈ Norm360(sidereal + ayanamsa) under Lahiri (pinned).
type EphTropicalSun struct {
	Eph siderealSun
	Aya ephemeris.Ayanamsa
}

// NewEphTropicalSun wires a Lahiri-based tropical Sun adapter.
func NewEphTropicalSun(eph siderealSun) *EphTropicalSun {
	return &EphTropicalSun{Eph: eph, Aya: ephemeris.AyanamsaLahiri}
}

// TropicalSunLongitude implements TropicalSun.
func (a *EphTropicalSun) TropicalSunLongitude(ctx context.Context, jd domain.JulianDay) (float64, error) {
	if a == nil || a.Eph == nil {
		return 0, fmt.Errorf("season: nil ephemeris")
	}
	ps, err := a.Eph.Positions(ctx, jd, a.Aya, []ephemeris.Body{ephemeris.Sun})
	if err != nil {
		return 0, err
	}
	var sid float64
	found := false
	for _, p := range ps {
		if p.Body == ephemeris.Sun {
			sid = p.Longitude
			found = true
			break
		}
	}
	if !found {
		return 0, fmt.Errorf("season: sun position missing")
	}
	aya, err := a.Eph.AyanamsaDegrees(ctx, jd, a.Aya)
	if err != nil {
		return 0, err
	}
	return ephemeris.Norm360(sid + aya), nil
}
