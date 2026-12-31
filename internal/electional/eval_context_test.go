package electional

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

type countingEclipseFinder struct {
	calls atomic.Int32
}

func (c *countingEclipseFinder) Find(_ context.Context, _ eclipse.FindRequest) ([]eclipse.Eclipse, error) {
	c.calls.Add(1)
	return nil, nil
}

type stubBSConverter struct {
	start, end time.Time
}

func (s stubBSConverter) BSYearFromAD(time.Time) (int, error) { return 2083, nil }

func (s stubBSConverter) YearADBounds(int) (time.Time, time.Time, error) {
	return s.start, s.end, nil
}

func TestEclipseSutakForBSYearSingleFind(t *testing.T) {
	ecl := &countingEclipseFinder{}
	svc := &Service{
		Eclipse: ecl,
		BS: stubBSConverter{
			start: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2027, 4, 13, 0, 0, 0, 0, time.UTC),
		},
	}
	loc := domain.Location{Latitude: 27.71, Longitude: 85.32, Timezone: "Asia/Kathmandu"}
	ctx := context.Background()
	_, err := svc.eclipseSutakForBSYear(ctx, 2083, loc, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.eclipseSutakForBSYear(ctx, 2083, loc, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if got := ecl.calls.Load(); got != 1 {
		t.Fatalf("Find calls = %d, want 1", got)
	}
}

func TestBuildEvalContextMergesTwoBSYears(t *testing.T) {
	ecl := &countingEclipseFinder{}
	svc := &Service{
		Eclipse: ecl,
		BS: stubBSConverter{
			start: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2027, 4, 13, 0, 0, 0, 0, time.UTC),
		},
	}
	rule := PurposeRule{ID: "buy_home", ForbidEclipseSutak: true}
	start := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	bs := multiYearBS{}
	svc.BS = bs
	ec, err := svc.buildEvalContext(context.Background(), rule,
		domain.Location{Latitude: 27.71, Longitude: 85.32, Timezone: "Asia/Kathmandu"},
		start, end, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if ec == nil {
		t.Fatal("nil eval context")
	}
	if ecl.calls.Load() < 1 {
		t.Fatalf("expected at least one Find, got %d", ecl.calls.Load())
	}
}

type multiYearBS struct{}

func (multiYearBS) BSYearFromAD(ad time.Time) (int, error) {
	if ad.Before(time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC)) {
		return 2082, nil
	}
	return 2083, nil
}

func (multiYearBS) YearADBounds(bsYear int) (time.Time, time.Time, error) {
	switch bsYear {
	case 2082:
		return time.Date(2025, 4, 14, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC), nil
	default:
		return time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
			time.Date(2027, 4, 13, 0, 0, 0, 0, time.UTC), nil
	}
}
