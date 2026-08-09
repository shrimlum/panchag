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
	"sync"
	"unsafe"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Client wraps Swiss Ephemeris with process-wide lock (SE is not thread-safe).
type Client struct {
	mu   sync.Mutex
	path string
}

// Open initializes Swiss Ephemeris with ephemeris file directory.
func Open(ephePath string) (ephemeris.Ephemeris, error) {
	c := &Client{path: ephePath}
	c.mu.Lock()
	defer c.mu.Unlock()
	cs := C.CString(ephePath)
	defer C.free(unsafe.Pointer(cs))
	C.swe_set_ephe_path(cs)
	return c, nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	C.swe_close()
	return nil
}

func (c *Client) AyanamsaDegrees(_ context.Context, jd domain.JulianDay, aya ephemeris.Ayanamsa) (float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := setSidMode(aya); err != nil {
		return 0, err
	}
	return float64(C.swe_get_ayanamsa_ut(C.double(jd))), nil
}

func setSidMode(aya ephemeris.Ayanamsa) error {
	var mode C.int32
	switch aya {
	case ephemeris.AyanamsaLahiri:
		mode = C.SE_SIDM_LAHIRI
	case ephemeris.AyanamsaRaman:
		mode = C.SE_SIDM_RAMAN
	case ephemeris.AyanamsaKrishnamurti:
		mode = C.SE_SIDM_KRISHNAMURTI
	case ephemeris.AyanamsaTrueChitra:
		mode = C.SE_SIDM_TRUE_CITRA
	default:
		return domain.ErrUnsupportedAyanamsa
	}
	C.swe_set_sid_mode(mode, 0, 0)
	return nil
}

func bodyID(b ephemeris.Body) (C.int32, error) {
	switch b {
	case ephemeris.Sun:
		return C.SE_SUN, nil
	case ephemeris.Moon:
		return C.SE_MOON, nil
	case ephemeris.Mercury:
		return C.SE_MERCURY, nil
	case ephemeris.Venus:
		return C.SE_VENUS, nil
	case ephemeris.Mars:
		return C.SE_MARS, nil
	case ephemeris.Jupiter:
		return C.SE_JUPITER, nil
	case ephemeris.Saturn:
		return C.SE_SATURN, nil
	case ephemeris.Rahu:
		return C.SE_MEAN_NODE, nil
	case ephemeris.Ketu:
		return C.SE_MEAN_NODE, nil
	default:
		return 0, fmt.Errorf("unknown body %v", b)
	}
}

func (c *Client) Positions(_ context.Context, jd domain.JulianDay, aya ephemeris.Ayanamsa, bodies []ephemeris.Body) ([]ephemeris.Position, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := setSidMode(aya); err != nil {
		return nil, err
	}
	out := make([]ephemeris.Position, 0, len(bodies))
	xx := make([]C.double, 6)
	serr := make([]C.char, 256)
	flags := C.int32(C.SEFLG_SWIEPH | C.SEFLG_SPEED | C.SEFLG_SIDEREAL)
	for _, b := range bodies {
		id, err := bodyID(b)
		if err != nil {
			return nil, err
		}
		rc := C.swe_calc_ut(C.double(jd), id, flags, &xx[0], &serr[0])
		if rc < 0 {
			return nil, fmt.Errorf("swe_calc_ut: %s", C.GoString(&serr[0]))
		}
		lon := float64(xx[0])
		speed := float64(xx[3])
		if b == ephemeris.Ketu {
			lon = ephemeris.Norm360(lon + 180)
		}
		out = append(out, ephemeris.Position{
			Body:       b,
			Longitude:  ephemeris.Norm360(lon),
			Speed:      speed,
			Retrograde: speed < 0,
		})
	}
	return out, nil
}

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
	c.mu.Lock()
	defer c.mu.Unlock()
	geopos := []C.double{C.double(loc.Longitude), C.double(loc.Latitude), C.double(loc.Altitude)}
	var tret [10]C.double
	serr := make([]C.char, 256)
	// epheflag: Swiss Ephemeris files only.
	epheflag := C.int32(C.SEFLG_SWIEPH)
	// rsmi: rise/set mode. Default = upper limb + refraction (matches Drik / newspapers).
	// Hindu middle-limb would be: rsmi | SE_BIT_HINDU_RISING (bits go on rsmi, not epheflag).
	rc := C.swe_rise_trans(
		C.double(after),
		body,
		nil,
		epheflag,
		rsmi,
		&geopos[0],
		1013.25, // standard sea-level pressure (hPa)
		15,      // typical air temperature (°C); 0°C default underestimates refraction timing
		&tret[0],
		&serr[0],
	)
	if rc < 0 {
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
	return domain.JulianDay(tret[0]), nil
}

// Ascendant returns sidereal ASC via swe_houses_ex (Whole Sign / equal ASC axis).
func (c *Client) Ascendant(_ context.Context, jd domain.JulianDay, loc domain.Location, aya ephemeris.Ayanamsa) (float64, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := setSidMode(aya); err != nil {
		return 0, err
	}
	cusp := make([]C.double, 13)
	ascmc := make([]C.double, 10)
	serr := make([]C.char, 256)
	flags := C.int32(C.SEFLG_SWIEPH | C.SEFLG_SIDEREAL)
	// 'E' = equal houses; ascmc[0] is the Ascendant (same ASC for Whole Sign).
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
		_ = serr
		return 0, fmt.Errorf("swe_houses_ex: failed rc=%d", int(rc))
	}
	return ephemeris.Norm360(float64(ascmc[0])), nil
}

// LagnaSource labels this adapter for kundali JSON.
func (c *Client) LagnaSource() string { return "houses_ex" }
