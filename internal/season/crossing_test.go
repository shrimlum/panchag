package season

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// linearSun advances tropical longitude at 1°/day from lon0 at t0.
type linearSun struct {
	t0   time.Time
	lon0 float64
	spd  float64 // deg/day
}

func (l linearSun) TropicalSunLongitude(_ context.Context, jd domain.JulianDay) (float64, error) {
	t := ephemeris.JulianDayToTime(jd)
	days := t.Sub(l.t0).Hours() / 24
	return ephemeris.Norm360(l.lon0 + l.spd*days), nil
}

func TestRefineCrossingKnown(t *testing.T) {
	t0 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	// At t0 lon=350; crosses 0° after 10 days → 2026-03-11 00:00 UTC
	sun := linearSun{t0: t0, lon0: 350, spd: 1}
	f := NewCrossingFinder(sun)
	lo := t0
	hi := t0.Add(20 * 24 * time.Hour)
	got, err := f.RefineCrossing(context.Background(), lo, hi, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := t0.Add(10 * 24 * time.Hour)
	if math.Abs(got.Sub(want).Seconds()) > 60 {
		t.Fatalf("got=%s want=%s", got, want)
	}
}

func TestFindInRangeFourCardinals(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Start just before vernal (lon=350); 1°/day → vernal ~Jan 11, then 90/180/270 later in 2026.
	sun := linearSun{t0: t0, lon0: 350, spd: 1}
	f := NewCrossingFinder(sun)
	evs, err := f.FindInRange(context.Background(), t0, t0.AddDate(1, 0, 5))
	if err != nil {
		t.Fatal(err)
	}
	byKind := map[Kind]Event{}
	for _, e := range evs {
		if e.Time.Year() == 2026 {
			byKind[e.Kind] = e
		}
	}
	if len(byKind) != 4 {
		t.Fatalf("2026 kinds=%d %+v", len(byKind), byKind)
	}
	if byKind[KindVernalEquinox].Time.Month() != time.January {
		t.Fatalf("vernal=%s", byKind[KindVernalEquinox].Time)
	}
}
