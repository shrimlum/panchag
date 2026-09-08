package season

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestServiceForYearWithFake(t *testing.T) {
	// tropical = Norm360(sidereal + aya). Start 2026-01-01 with tropical≈280° so
	// vernal (~0°) falls ~80 days later; remaining cardinals follow within the year.
	eph := fake.New()
	eph.AyanamsaDeg = 24.2
	eph.SunSpeed = 0.9856
	jan1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	eph.BaseJD = ephemeris.TimeToJulianDay(jan1)
	trop0 := 280.0
	eph.SunLon0 = ephemeris.Norm360(trop0 - eph.AyanamsaDeg)

	svc := NewService(eph)
	res, err := svc.ForYear(context.Background(), YearRequest{Year: 2026, TZ: "Asia/Kathmandu"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Scheme != SchemeTropicalSunCardinalsV1 || res.Year != 2026 {
		t.Fatalf("%+v", res)
	}
	if len(res.Events) != 4 {
		t.Fatalf("events=%d %+v", len(res.Events), res.Events)
	}
	seen := map[Kind]bool{}
	var prev time.Time
	for i, e := range res.Events {
		if e.Scheme != SchemeTropicalSunCardinalsV1 {
			t.Fatalf("event scheme=%s", e.Scheme)
		}
		if e.TimeLocal == "" {
			t.Fatalf("missing time_local: %+v", e)
		}
		seen[e.Kind] = true
		if i > 0 && !e.Time.After(prev) {
			t.Fatalf("not sorted: %s then %s", prev, e.Time)
		}
		prev = e.Time
	}
	for _, k := range AllKinds() {
		if !seen[k] {
			t.Fatalf("missing %s in %+v", k, seen)
		}
	}
}

func TestServiceInvalidYear(t *testing.T) {
	svc := NewService(fake.New())
	_, err := svc.ForYear(context.Background(), YearRequest{Year: 0})
	if err == nil {
		t.Fatal("expected error")
	}
}
