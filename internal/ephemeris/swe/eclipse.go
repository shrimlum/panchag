//go:build cgo && swiss

package swe

/*
#cgo CFLAGS: -I${SRCDIR}/../../../third_party/swisseph
#cgo LDFLAGS: -L${SRCDIR}/../../../third_party/swisseph -lswe -lm
#cgo linux LDFLAGS: -ldl
#include "swephexp.h"
*/
import "C"

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// FindEclipses implements ephemeris.EclipseFinder using SE when_glob / when APIs.
func (c *Client) FindEclipses(ctx context.Context, from, to domain.JulianDay) ([]ephemeris.EclipseEvent, error) {
	if float64(to) <= float64(from) {
		return nil, fmt.Errorf("swe: empty eclipse range")
	}
	var out []ephemeris.EclipseEvent
	sol, err := c.findSolar(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out = append(out, sol...)
	lun, err := c.findLunar(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out = append(out, lun...)
	return out, nil
}

func (c *Client) findSolar(ctx context.Context, from, to domain.JulianDay) ([]ephemeris.EclipseEvent, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []ephemeris.EclipseEvent
	t := from
	tret := make([]C.double, 10)
	serr := make([]C.char, 256)
	ifl := C.int32(C.SEFLG_SWIEPH)
	for float64(t) < float64(to) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rc := C.swe_sol_eclipse_when_glob(
			C.double(t),
			ifl,
			C.int32(C.SE_ECL_ALLTYPES_SOLAR),
			&tret[0],
			0,
			&serr[0],
		)
		if rc < 0 {
			break
		}
		peak := domain.JulianDay(tret[0])
		if float64(peak) > float64(to) {
			break
		}
		detail := solarEclipseDetail(int(rc))
		out = append(out, ephemeris.EclipseEvent{
			Kind:    ephemeris.EclipseSolar,
			Peak:    ephemeris.JulianDayToTime(peak),
			Detail:  detail,
			Partial: rc&C.SE_ECL_PARTIAL != 0,
			Total:   rc&C.SE_ECL_TOTAL != 0 || rc&C.SE_ECL_ANNULAR != 0 || rc&C.SE_ECL_ANNULAR_TOTAL != 0,
		})
		t = peak + domain.JulianDay(1)
	}
	return out, nil
}

func (c *Client) findLunar(ctx context.Context, from, to domain.JulianDay) ([]ephemeris.EclipseEvent, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []ephemeris.EclipseEvent
	t := from
	tret := make([]C.double, 10)
	serr := make([]C.char, 256)
	ifl := C.int32(C.SEFLG_SWIEPH)
	for float64(t) < float64(to) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rc := C.swe_lun_eclipse_when(
			C.double(t),
			ifl,
			C.int32(C.SE_ECL_ALLTYPES_LUNAR),
			&tret[0],
			0,
			&serr[0],
		)
		if rc < 0 {
			break
		}
		peak := domain.JulianDay(tret[0])
		if float64(peak) > float64(to) {
			break
		}
		detail := lunarEclipseDetail(int(rc))
		out = append(out, ephemeris.EclipseEvent{
			Kind:    ephemeris.EclipseLunar,
			Peak:    ephemeris.JulianDayToTime(peak),
			Detail:  detail,
			Partial: rc&C.SE_ECL_PARTIAL != 0 || rc&C.SE_ECL_PENUMBRAL != 0,
			Total:   rc&C.SE_ECL_TOTAL != 0,
		})
		t = peak + domain.JulianDay(1)
	}
	return out, nil
}

func solarEclipseDetail(rc int) string {
	switch {
	case rc&int(C.SE_ECL_TOTAL) != 0:
		return "Total solar eclipse (SE)"
	case rc&int(C.SE_ECL_ANNULAR) != 0:
		return "Annular solar eclipse (SE)"
	case rc&int(C.SE_ECL_ANNULAR_TOTAL) != 0:
		return "Hybrid solar eclipse (SE)"
	case rc&int(C.SE_ECL_PARTIAL) != 0:
		return "Partial solar eclipse (SE)"
	default:
		return "Solar eclipse (SE)"
	}
}

func lunarEclipseDetail(rc int) string {
	switch {
	case rc&int(C.SE_ECL_TOTAL) != 0:
		return "Total lunar eclipse (SE)"
	case rc&int(C.SE_ECL_PARTIAL) != 0:
		return "Partial lunar eclipse (SE)"
	case rc&int(C.SE_ECL_PENUMBRAL) != 0:
		return "Penumbral lunar eclipse (SE)"
	default:
		return "Lunar eclipse (SE)"
	}
}
