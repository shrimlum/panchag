package electional_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestDayOverlapsSutak(t *testing.T) {
	loc := time.UTC
	sunrise := time.Date(2026, 3, 14, 6, 0, 0, 0, loc)
	nextSunrise := sunrise.Add(24 * time.Hour)
	sutak := []electional.SutakInterval{{
		Start: time.Date(2026, 3, 14, 0, 0, 0, 0, loc),
		End:   time.Date(2026, 3, 14, 8, 0, 0, 0, loc),
	}}

	if !electional.DayOverlapsSutak(sunrise, nextSunrise, sutak) {
		t.Fatal("expected overlap")
	}
	if electional.DayOverlapsSutak(sunrise, nextSunrise, nil) {
		t.Fatal("expected no overlap for empty intervals")
	}
	away := []electional.SutakInterval{{
		Start: time.Date(2026, 4, 1, 0, 0, 0, 0, loc),
		End:   time.Date(2026, 4, 1, 8, 0, 0, 0, loc),
	}}
	if electional.DayOverlapsSutak(sunrise, nextSunrise, away) {
		t.Fatal("expected no overlap for distant sutak")
	}
}

func TestCheckGatesEclipseSutak(t *testing.T) {
	rule := electional.PurposeRule{ID: "marriage", ForbidEclipseSutak: true}
	snap := electional.DaySnapshot{EclipseSutak: true}
	ok, reasons := electional.CheckGates(rule, snap, electional.AnchorContext{})
	if ok || len(reasons) == 0 || reasons[0] != "eclipse_sutak forbidden" {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}

func TestResolveBSYears(t *testing.T) {
	start := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	bs := stubBS{
		years: map[string]int{
			"2026-04-01": 2082,
			"2026-04-30": 2083,
		},
	}
	years, err := electional.ResolveBSYears(bs, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(years) != 2 || years[0] != 2082 || years[1] != 2083 {
		t.Fatalf("years=%v", years)
	}
}

type stubBS struct {
	years map[string]int
}

func (s stubBS) BSYearFromAD(ad time.Time) (int, error) {
	y, ok := s.years[ad.Format("2006-01-02")]
	if !ok {
		return 0, nil
	}
	return y, nil
}

func (s stubBS) YearADBounds(bsYear int) (time.Time, time.Time, error) {
	switch bsYear {
	case 2082:
		return time.Date(2025, 4, 14, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC), nil
	case 2083:
		return time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
			time.Date(2027, 4, 13, 0, 0, 0, 0, time.UTC), nil
	default:
		return time.Time{}, time.Time{}, nil
	}
}
