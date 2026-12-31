package anga_test

import (
	"context"
	"testing"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestLunarMonthFromSunSign(t *testing.T) {
	m := anga.LunarMonthFromSunSign(10)
	if m.Number != 2 || m.Name != "Vaishakha" || m.Scheme != anga.SchemeAmantaSunSign {
		t.Fatalf("%+v", m)
	}
	m = anga.LunarMonthFromSunSign(350)
	if m.Number != 1 || m.Name != "Chaitra" {
		t.Fatalf("%+v", m)
	}
}

func TestLunarMonthAmantaFake(t *testing.T) {
	eph := fake.New()
	ctx := context.Background()
	at := eph.BaseJD
	m, err := anga.LunarMonthAmanta(ctx, eph, at, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if m.Scheme != anga.SchemeAmanta {
		t.Fatalf("scheme=%s", m.Scheme)
	}
	if m.Number < 1 || m.Number > 12 || m.Name == "" {
		t.Fatalf("%+v", m)
	}

	last, err := anga.FindNewMoonBefore(ctx, eph, at, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	next, err := anga.FindNewMoonAfter(ctx, eph, at, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if !(last < at && !(next < at)) {
		t.Fatalf("last=%v at=%v next=%v", last, at, next)
	}
	for _, label := range []struct {
		name string
		jd   domain.JulianDay
	}{{"last", last}, {"next", next}} {
		pos, err := eph.Positions(ctx, label.jd, ephemeris.AyanamsaLahiri, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
		if err != nil {
			t.Fatal(err)
		}
		var sun, moon float64
		for _, p := range pos {
			if p.Body == ephemeris.Sun {
				sun = p.Longitude
			}
			if p.Body == ephemeris.Moon {
				moon = p.Longitude
			}
		}
		el := ephemeris.Norm360(moon - sun)
		if el > 0.5 && el < 359.5 {
			t.Fatalf("elong at %s new moon is %.4f (want ~0)", label.name, el)
		}
	}
}
