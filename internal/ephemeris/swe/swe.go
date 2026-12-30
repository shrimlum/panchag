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
	"os"
	"path/filepath"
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
	c.lock()
	defer c.unlock()
	cs := C.CString(ephePath)
	defer C.free(unsafe.Pointer(cs))
	C.swe_set_ephe_path(cs)
	if err := verifySwissEphe(ephePath); err != nil {
		C.swe_close()
		return nil, err
	}
	return c, nil
}

func verifySwissEphe(ephePath string) error {
	dir := ephePath
	if dir == "" {
		dir = os.Getenv("SE_EPHE_PATH")
	}
	if dir != "" {
		if _, err := os.Stat(filepath.Join(dir, "sepl_18.se1")); err != nil {
			return fmt.Errorf("swiss ephemeris files unavailable: %w", err)
		}
	}
	xx := make([]C.double, 6)
	serr := make([]C.char, 256)
	jd := C.double(2451545.0) // J2000
	rc := C.swe_calc_ut(jd, C.SE_SUN, C.SEFLG_SWIEPH, &xx[0], &serr[0])
	if rc < 0 {
		return fmt.Errorf("swiss ephemeris: %s", C.GoString(&serr[0]))
	}
	if rc&C.SEFLG_SWIEPH == 0 {
		return fmt.Errorf("swiss ephemeris files unavailable: %s", C.GoString(&serr[0]))
	}
	return nil
}

func (c *Client) Close() error {
	c.lock()
	defer c.unlock()
	C.swe_close()
	return nil
}

func (c *Client) AyanamsaDegrees(_ context.Context, jd domain.JulianDay, aya ephemeris.Ayanamsa) (float64, error) {
	c.lock()
	defer c.unlock()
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
	c.lock()
	defer c.unlock()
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

// LagnaSource labels this adapter for kundali JSON.
func (c *Client) LagnaSource() string { return "houses_ex" }
