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

// Declination returns true equatorial declination (degrees) via swe_calc_ut EQUATORIAL.
func (c *Client) Declination(_ context.Context, jd domain.JulianDay, b ephemeris.Body) (float64, error) {
	c.lock()
	defer c.unlock()
	id, err := bodyID(b)
	if err != nil {
		return 0, err
	}
	xx := make([]C.double, 6)
	serr := make([]C.char, 256)
	flags := C.int32(C.SEFLG_SWIEPH | C.SEFLG_EQUATORIAL)
	rc := C.swe_calc_ut(C.double(jd), id, flags, &xx[0], &serr[0])
	if rc < 0 {
		return 0, fmt.Errorf("swe_calc_ut decl: %s", C.GoString(&serr[0]))
	}
	return float64(xx[1]), nil
}

// Aphelion returns sidereal aphelion longitude (seeghrocha) via swe_nod_aps_ut.
func (c *Client) Aphelion(_ context.Context, jd domain.JulianDay, b ephemeris.Body, aya ephemeris.Ayanamsa) (float64, error) {
	c.lock()
	defer c.unlock()
	if err := setSidMode(aya); err != nil {
		return 0, err
	}
	id, err := bodyID(b)
	if err != nil {
		return 0, err
	}
	xnasc := make([]C.double, 6)
	xndsc := make([]C.double, 6)
	xperi := make([]C.double, 6)
	xaphe := make([]C.double, 6)
	serr := make([]C.char, 256)
	flags := C.int32(C.SEFLG_SWIEPH | C.SEFLG_SIDEREAL)
	rc := C.swe_nod_aps_ut(
		C.double(jd),
		id,
		flags,
		C.SE_NODBIT_MEAN,
		&xnasc[0], &xndsc[0], &xperi[0], &xaphe[0],
		&serr[0],
	)
	if rc < 0 {
		return 0, fmt.Errorf("swe_nod_aps_ut: %s", C.GoString(&serr[0]))
	}
	return ephemeris.Norm360(float64(xaphe[0])), nil
}

// HelioLongitude returns sidereal heliocentric ecliptic longitude.
func (c *Client) HelioLongitude(_ context.Context, jd domain.JulianDay, b ephemeris.Body, aya ephemeris.Ayanamsa) (float64, error) {
	c.lock()
	defer c.unlock()
	if err := setSidMode(aya); err != nil {
		return 0, err
	}
	id, err := bodyID(b)
	if err != nil {
		return 0, err
	}
	xx := make([]C.double, 6)
	serr := make([]C.char, 256)
	flags := C.int32(C.SEFLG_SWIEPH | C.SEFLG_SIDEREAL | C.SEFLG_HELCTR)
	rc := C.swe_calc_ut(C.double(jd), id, flags, &xx[0], &serr[0])
	if rc < 0 {
		return 0, fmt.Errorf("swe_calc_ut helio: %s", C.GoString(&serr[0]))
	}
	return ephemeris.Norm360(float64(xx[0])), nil
}
