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
	"math"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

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
