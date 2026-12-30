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
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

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
