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
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// FindEclipses implements ephemeris.EclipseFinder using SE when_glob / when / when_loc APIs.
func (c *Client) FindEclipses(ctx context.Context, req ephemeris.EclipseSearch) ([]ephemeris.EclipseEvent, error) {
	if float64(req.To) <= float64(req.From) {
		return nil, fmt.Errorf("swe: empty eclipse range")
	}
	c.mu.Lock()
	defer c.mu.Unlock()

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
			break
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
			break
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

func (c *Client) enrichLocal(ev ephemeris.EclipseEvent, geo [3]C.double) (*ephemeris.EclipseLocal, bool) {
	peakJD := ephemeris.TimeToJulianDay(ev.Peak.UTC())
	attr := make([]C.double, 20)
	serr := make([]C.char, 256)
	ifl := C.int32(C.SEFLG_SWIEPH)

	var rc C.int32
	if ev.Kind == ephemeris.EclipseSolar {
		rc = C.swe_sol_eclipse_how(C.double(peakJD), ifl, &geo[0], &attr[0], &serr[0])
	} else {
		rc = C.swe_lun_eclipse_how(C.double(peakJD), ifl, &geo[0], &attr[0], &serr[0])
	}

	var typ ephemeris.EclipseType
	var magnitude, obscuration, sunAlt, moonAlt float64
	if rc >= 0 {
		if ev.Kind == ephemeris.EclipseSolar {
			typ, _, _, _, _ = mapSolarFlags(int(rc))
			magnitude = float64(attr[0])
			obscuration = float64(attr[2])
			sunAlt = float64(attr[5])
		} else {
			typ, _, _, _, _ = mapLunarFlags(int(rc))
			magnitude = float64(attr[0])
			moonAlt = float64(attr[3])
			if typ == ephemeris.EclipseTypePenumbral && magnitude == 0 {
				magnitude = float64(attr[1])
			}
		}
	} else {
		typ = ephemeris.EclipseTypeNone
	}

	contacts := ephemeris.EclipseContacts{Max: ev.Peak}
	tret := make([]C.double, 10)
	locAttr := make([]C.double, 20)
	var locRC C.int32
	start := peakJD - domain.JulianDay(1)
	if ev.Kind == ephemeris.EclipseSolar {
		locRC = C.swe_sol_eclipse_when_loc(C.double(start), ifl, &geo[0], &tret[0], &locAttr[0], 0, &serr[0])
	} else {
		locRC = C.swe_lun_eclipse_when_loc(C.double(start), ifl, &geo[0], &tret[0], &locAttr[0], 0, &serr[0])
	}
	if locRC >= 0 {
		localPeak := domain.JulianDay(tret[0])
		if math.Abs(float64(localPeak-peakJD)) <= 1.5 {
			if ev.Kind == ephemeris.EclipseSolar {
				contacts = contactsFromSolarLocalTret(tret)
			} else {
				contacts = contactsFromLunarTret(tret)
			}
			contacts.Max = ephemeris.JulianDayToTime(localPeak)
			if rc < 0 {
				if ev.Kind == ephemeris.EclipseSolar {
					typ, _, _, _, _ = mapSolarFlags(int(locRC))
					magnitude = float64(locAttr[0])
					obscuration = float64(locAttr[2])
					sunAlt = float64(locAttr[5])
				} else {
					typ, _, _, _, _ = mapLunarFlags(int(locRC))
					magnitude = float64(locAttr[0])
					moonAlt = float64(locAttr[3])
				}
			}
		}
	}

	visible := false
	if locRC >= 0 {
		localPeak := domain.JulianDay(tret[0])
		if math.Abs(float64(localPeak-peakJD)) <= 1.5 {
			visible = true
			if typ == ephemeris.EclipseTypeNone {
				typ = ev.Type
			}
		}
	}
	if rc >= 0 && typ != ephemeris.EclipseTypeNone {
		visible = true
	}
	if ev.Kind == ephemeris.EclipseSolar {
		visible = visible && sunAlt > 0
	}

	return &ephemeris.EclipseLocal{
		Visible: visible, Type: typ, Magnitude: magnitude,
		Obscuration: obscuration, SunAlt: sunAlt, MoonAlt: moonAlt, Contacts: contacts,
	}, true
}

// contactsFromSolarLocalTret maps swe_sol_eclipse_when_loc tret:
// [1]=first, [2]=second, [3]=third, [4]=fourth contact.
func contactsFromSolarLocalTret(tret []C.double) ephemeris.EclipseContacts {
	c := ephemeris.EclipseContacts{Max: ephemeris.JulianDayToTime(domain.JulianDay(tret[0]))}
	c.First = jdPtr(tret, 1)
	c.Second = jdPtr(tret, 2)
	c.Third = jdPtr(tret, 3)
	c.Fourth = jdPtr(tret, 4)
	return c
}

// contactsFromSolarGlobalTret maps swe_sol_eclipse_when_glob tret:
// [2]=eclipse begin, [3]=eclipse end, [4]/[5]=totality.
func contactsFromSolarGlobalTret(tret []C.double) ephemeris.EclipseContacts {
	c := ephemeris.EclipseContacts{Max: ephemeris.JulianDayToTime(domain.JulianDay(tret[0]))}
	c.First = jdPtr(tret, 2)
	c.Fourth = jdPtr(tret, 3)
	c.Second = jdPtr(tret, 4)
	c.Third = jdPtr(tret, 5)
	return c
}

// contactsFromLunarTret maps swe_lun_eclipse_when / when_loc tret into
// First/Fourth = umbral (partial) begin/end (Drik "Lunar Eclipse Starts/Ends"),
// Second/Third = totality begin/end.
// SE layout: [2]=partial begin, [3]=partial end, [4]=totality begin, [5]=totality end,
// [6]=penumbral begin, [7]=penumbral end (not mapped into API contacts).
func contactsFromLunarTret(tret []C.double) ephemeris.EclipseContacts {
	c := ephemeris.EclipseContacts{Max: ephemeris.JulianDayToTime(domain.JulianDay(tret[0]))}
	c.First = jdPtr(tret, 2)
	c.Fourth = jdPtr(tret, 3)
	c.Second = jdPtr(tret, 4)
	c.Third = jdPtr(tret, 5)
	c.PenumbralFirst = jdPtr(tret, 6)
	c.PenumbralFourth = jdPtr(tret, 7)
	return c
}

func jdPtr(tret []C.double, i int) *time.Time {
	if i < 0 || i >= len(tret) || tret[i] <= 0 {
		return nil
	}
	t := ephemeris.JulianDayToTime(domain.JulianDay(tret[i]))
	return &t
}

func mapSolarFlags(rc int) (ephemeris.EclipseType, bool, bool, bool, bool) {
	hybrid := rc&int(C.SE_ECL_ANNULAR_TOTAL) != 0
	annular := rc&int(C.SE_ECL_ANNULAR) != 0
	total := rc&int(C.SE_ECL_TOTAL) != 0
	partial := rc&int(C.SE_ECL_PARTIAL) != 0
	switch {
	case hybrid:
		return ephemeris.EclipseTypeHybrid, true, true, true, false
	case total:
		return ephemeris.EclipseTypeTotal, true, true, false, false
	case annular:
		return ephemeris.EclipseTypeAnnular, true, true, true, false
	case partial:
		return ephemeris.EclipseTypePartial, true, false, false, false
	default:
		return ephemeris.EclipseTypeNone, false, false, false, false
	}
}

func mapLunarFlags(rc int) (ephemeris.EclipseType, bool, bool, bool, bool) {
	total := rc&int(C.SE_ECL_TOTAL) != 0
	partial := rc&int(C.SE_ECL_PARTIAL) != 0
	penumbral := rc&int(C.SE_ECL_PENUMBRAL) != 0
	switch {
	case total:
		return ephemeris.EclipseTypeTotal, true, true, false, false
	case partial:
		return ephemeris.EclipseTypePartial, true, false, false, false
	case penumbral:
		return ephemeris.EclipseTypePenumbral, false, false, false, true
	default:
		return ephemeris.EclipseTypeNone, false, false, false, false
	}
}

func solarDetail(typ ephemeris.EclipseType) string {
	switch typ {
	case ephemeris.EclipseTypeTotal:
		return "Total solar eclipse (SE)"
	case ephemeris.EclipseTypeAnnular:
		return "Annular solar eclipse (SE)"
	case ephemeris.EclipseTypeHybrid:
		return "Hybrid solar eclipse (SE)"
	case ephemeris.EclipseTypePartial:
		return "Partial solar eclipse (SE)"
	default:
		return "Solar eclipse (SE)"
	}
}

func lunarDetail(typ ephemeris.EclipseType) string {
	switch typ {
	case ephemeris.EclipseTypeTotal:
		return "Total lunar eclipse (SE)"
	case ephemeris.EclipseTypePartial:
		return "Partial lunar eclipse (SE)"
	case ephemeris.EclipseTypePenumbral:
		return "Penumbral lunar eclipse (SE)"
	default:
		return "Lunar eclipse (SE)"
	}
}
