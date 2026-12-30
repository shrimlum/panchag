//go:build cgo && swiss

package swe

/*
#cgo CFLAGS: -I${SRCDIR}/../../../third_party/swisseph
#cgo LDFLAGS: -L${SRCDIR}/../../../third_party/swisseph -lswe -lm
#cgo linux LDFLAGS: -ldl
#include "swephexp.h"
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Ascendant returns sidereal ASC via swe_houses_ex (Whole Sign / equal ASC axis).
func (c *Client) Ascendant(ctx context.Context, jd domain.JulianDay, loc domain.Location, aya ephemeris.Ayanamsa) (float64, error) {
	ang, err := c.Angles(ctx, jd, loc, aya)
	if err != nil {
		return 0, err
	}
	return ang.Asc, nil
}

// Angles returns sidereal Asc and MC via swe_houses_ex.
func (c *Client) Angles(_ context.Context, jd domain.JulianDay, loc domain.Location, aya ephemeris.Ayanamsa) (ephemeris.ChartAngles, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return ephemeris.ChartAngles{}, err
	}
	c.lock()
	defer c.unlock()
	if err := setSidMode(aya); err != nil {
		return ephemeris.ChartAngles{}, err
	}
	cusp := make([]C.double, 13)
	ascmc := make([]C.double, 10)
	flags := C.int32(C.SEFLG_SWIEPH | C.SEFLG_SIDEREAL)
	// 'E' = equal houses; ascmc[0]=Asc, ascmc[1]=MC (true midheaven).
	rc := C.swe_houses_ex(
		C.double(jd),
		flags,
		C.double(loc.Latitude),
		C.double(loc.Longitude),
		C.int('E'),
		&cusp[0],
		&ascmc[0],
	)
	if rc < 0 {
		return ephemeris.ChartAngles{}, fmt.Errorf("swe_houses_ex: failed rc=%d", int(rc))
	}
	return ephemeris.ChartAngles{
		Asc: ephemeris.Norm360(float64(ascmc[0])),
		MC:  ephemeris.Norm360(float64(ascmc[1])),
	}, nil
}
