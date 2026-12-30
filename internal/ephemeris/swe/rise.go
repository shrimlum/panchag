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

func (c *Client) Sunrise(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	return c.rise(loc, after, C.SE_SUN, C.SE_CALC_RISE)
}

func (c *Client) Sunset(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	return c.rise(loc, after, C.SE_SUN, C.SE_CALC_SET)
}

func (c *Client) Moonrise(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	return c.rise(loc, after, C.SE_MOON, C.SE_CALC_RISE)
}

func (c *Client) Moonset(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	return c.rise(loc, after, C.SE_MOON, C.SE_CALC_SET)
}

func (c *Client) rise(loc domain.Location, after domain.JulianDay, body, rsmi C.int32) (domain.JulianDay, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return 0, err
	}
	c.lock()
	defer c.unlock()
	geopos := []C.double{C.double(loc.Longitude), C.double(loc.Latitude), C.double(loc.Altitude)}
	var tret [10]C.double
	serr := make([]C.char, 256)
	epheflag := C.int32(C.SEFLG_SWIEPH)
	// Default rsmi = upper limb + refraction (newspaper / Drik-class).
	// Hindu middle-limb: rsmi | SE_BIT_HINDU_RISING.
	rc := C.swe_rise_trans(
		C.double(after),
		body,
		nil,
		epheflag,
		rsmi,
		&geopos[0],
		1013.25, // hPa; sea-level standard
		15,      // °C; swe default 0°C underestimates refraction timing
		&tret[0],
		&serr[0],
	)
	if rc == -2 {
		msg := C.GoString(&serr[0])
		switch {
		case body == C.SE_MOON && rsmi == C.SE_CALC_RISE:
			return 0, fmt.Errorf("%w: %s", domain.ErrNoMoonrise, msg)
		case body == C.SE_MOON && rsmi == C.SE_CALC_SET:
			return 0, fmt.Errorf("%w: %s", domain.ErrNoMoonset, msg)
		case rsmi == C.SE_CALC_RISE:
			return 0, fmt.Errorf("%w: %s", domain.ErrNoSunrise, msg)
		default:
			return 0, fmt.Errorf("%w: %s", domain.ErrNoSunset, msg)
		}
	}
	if rc < 0 {
		return 0, fmt.Errorf("swe_rise_trans: %s", C.GoString(&serr[0]))
	}
	return domain.JulianDay(tret[0]), nil
}
