package sutak_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional/sutak"
)

func TestDayOverlaps(t *testing.T) {
	t.Parallel()
	loc := time.UTC
	sunrise := time.Date(2026, 3, 14, 6, 0, 0, 0, loc)
	nextSunrise := sunrise.Add(24 * time.Hour)
	intervals := []sutak.Interval{{
		Start: time.Date(2026, 3, 14, 0, 0, 0, 0, loc),
		End:   time.Date(2026, 3, 14, 8, 0, 0, 0, loc),
	}}
	if !sutak.DayOverlaps(sunrise, nextSunrise, intervals) {
		t.Fatal("expected overlap")
	}
	if sutak.DayOverlaps(sunrise, nextSunrise, nil) {
		t.Fatal("expected no overlap")
	}
}
