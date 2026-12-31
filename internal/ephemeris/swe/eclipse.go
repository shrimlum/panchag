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

// FindEclipses implements ephemeris.EclipseFinder using SE when_glob / when / when_loc APIs.
func (c *Client) FindEclipses(ctx context.Context, req ephemeris.EclipseSearch) ([]ephemeris.EclipseEvent, error) {
	if float64(req.To) <= float64(req.From) {
		return nil, fmt.Errorf("swe: empty eclipse range")
	}
	c.lock()
	defer c.unlock()

	var out []ephemeris.EclipseEvent
	sol, err := c.findSolarGlobal(ctx, req.From, req.To)
	if err != nil {
		return nil, err
	}
	out = append(out, sol...)
	lun, err := c.findLunarGlobal(ctx, req.From, req.To)
	if err != nil {
		return nil, err
	}
	out = append(out, lun...)

	if req.Location != nil {
		geo := geopos(*req.Location)
		for i := range out {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			loc, ok := c.enrichLocal(out[i], geo)
			if ok {
				out[i].Local = loc
			}
		}
	}
	return out, nil
}

func geopos(loc domain.Location) [3]C.double {
	return [3]C.double{C.double(loc.Longitude), C.double(loc.Latitude), C.double(loc.Altitude)}
}

func (c *Client) findSolarGlobal(ctx context.Context, from, to domain.JulianDay) ([]ephemeris.EclipseEvent, error) {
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
			C.double(t), ifl, C.int32(C.SE_ECL_ALLTYPES_SOLAR), &tret[0], 0, &serr[0],
		)
		if rc < 0 {
			return nil, fmt.Errorf("swe_sol_eclipse_when_glob: %s", C.GoString(&serr[0]))
		}
		peak := domain.JulianDay(tret[0])
		if float64(peak) > float64(to) {
			break
		}
		ev := buildSolarEvent(int(rc), peak)
		// when_glob: tret[2]=begin, tret[3]=end, tret[4]/[5]=totality
		ev.Contacts = contactsFromSolarGlobalTret(tret)
		out = append(out, ev)
		t = peak + domain.JulianDay(1)
	}
	return out, nil
}

func (c *Client) findLunarGlobal(ctx context.Context, from, to domain.JulianDay) ([]ephemeris.EclipseEvent, error) {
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
			C.double(t), ifl, C.int32(C.SE_ECL_ALLTYPES_LUNAR), &tret[0], 0, &serr[0],
		)
		if rc < 0 {
			return nil, fmt.Errorf("swe_lun_eclipse_when: %s", C.GoString(&serr[0]))
		}
		peak := domain.JulianDay(tret[0])
		if float64(peak) > float64(to) {
			break
		}
		ev := buildLunarEvent(int(rc), peak)
		ev.Contacts = contactsFromLunarTret(tret)
		out = append(out, ev)
		t = peak + domain.JulianDay(1)
	}
	return out, nil
}

func buildSolarEvent(rc int, peak domain.JulianDay) ephemeris.EclipseEvent {
	typ, partial, total, annular, penumbral := mapSolarFlags(rc)
	return ephemeris.EclipseEvent{
		Kind: ephemeris.EclipseSolar, Type: typ, Peak: ephemeris.JulianDayToTime(peak),
		Partial: partial, Total: total, Annular: annular, Penumbral: penumbral,
		Detail: solarDetail(typ),
	}
}

func buildLunarEvent(rc int, peak domain.JulianDay) ephemeris.EclipseEvent {
	typ, partial, total, annular, penumbral := mapLunarFlags(rc)
	return ephemeris.EclipseEvent{
		Kind: ephemeris.EclipseLunar, Type: typ, Peak: ephemeris.JulianDayToTime(peak),
		Partial: partial, Total: total, Annular: annular, Penumbral: penumbral,
		Detail: lunarDetail(typ),
	}
}
