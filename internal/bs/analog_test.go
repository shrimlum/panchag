package bs_test

import (
	"strconv"
	"testing"

	"github.com/shrimlum/panchang/internal/bs"
)

const lastPinnedCivilYear = 2083

func officialCivilThrough(t *testing.T, civil *bs.Calendar, through int) *bs.Calendar {
	t.Helper()
	out := &bs.Calendar{
		Scheme:      civil.Scheme,
		EpochAD:     civil.EpochAD,
		EpochBSYear: civil.EpochBSYear,
		Years:       map[string][]int{},
	}
	for yStr, months := range civil.Years {
		y, err := strconv.Atoi(yStr)
		if err != nil || y > through {
			continue
		}
		cp := make([]int, len(months))
		copy(cp, months)
		out.Years[yStr] = cp
	}
	return out
}

func TestAnalogMonthLengthsUsesLatestMatchingAstroYear(t *testing.T) {
	root := repoRoot(t)
	astro, err := bs.LoadCalendarJSON(bs.DefaultGeneratedPath(root))
	if err != nil {
		t.Fatal(err)
	}
	civil, err := bs.LoadCalendarJSON(bs.DefaultCivilPath(root))
	if err != nil {
		t.Fatal(err)
	}
	official := officialCivilThrough(t, civil, lastPinnedCivilYear)

	got, analogYear, err := bs.AnalogMonthLengths(astro, official, 2084)
	if err != nil {
		t.Fatal(err)
	}
	if analogYear != 2045 {
		t.Fatalf("analog year=%d want 2045", analogYear)
	}
	want := official.Years["2045"]
	if len(got) != 12 {
		t.Fatalf("len=%d", len(got))
	}
	for i := 0; i < 12; i++ {
		if got[i] != want[i] {
			t.Fatalf("2084 month %d: got %d want %d (from 2045)", i+1, got[i], want[i])
		}
	}
}

func TestAnalogBacktestRecentOfficialYears(t *testing.T) {
	root := repoRoot(t)
	astro, err := bs.LoadCalendarJSON(bs.DefaultGeneratedPath(root))
	if err != nil {
		t.Fatal(err)
	}
	civil, err := bs.LoadCalendarJSON(bs.DefaultCivilPath(root))
	if err != nil {
		t.Fatal(err)
	}

	match, compared := 0, 0
	for year := 2070; year <= lastPinnedCivilYear; year++ {
		prior := officialCivilThrough(t, civil, year-1)
		pred, _, err := bs.AnalogMonthLengths(astro, prior, year)
		if err != nil {
			t.Fatalf("year %d: %v", year, err)
		}
		truth := civil.Years[strconv.Itoa(year)]
		for i := 0; i < 12; i++ {
			compared++
			if pred[i] == truth[i] {
				match++
			}
		}
	}
	pct := 100 * float64(match) / float64(compared)
	if pct < 90 {
		t.Fatalf("analog backtest 2070-%d: %.1f%% month match (%d/%d), want >= 90%%",
			lastPinnedCivilYear, pct, match, compared)
	}
}

func TestReferenceProjectionsMatchAnalog(t *testing.T) {
	root := repoRoot(t)
	astro, err := bs.LoadCalendarJSON(bs.DefaultGeneratedPath(root))
	if err != nil {
		t.Fatal(err)
	}
	civil, err := bs.LoadCalendarJSON(bs.DefaultCivilPath(root))
	if err != nil {
		t.Fatal(err)
	}
	official := officialCivilThrough(t, civil, lastPinnedCivilYear)

	minY, maxY := astro.MinMaxYear()
	if maxY < 2100 {
		t.Fatalf("generated calendar ends at %d, need through 2100", maxY)
	}
	_ = minY

	for year := lastPinnedCivilYear + 1; year <= 2100; year++ {
		pred, _, err := bs.AnalogMonthLengths(astro, official, year)
		if err != nil {
			t.Fatalf("project %d: %v", year, err)
		}
		got, ok := civil.Years[strconv.Itoa(year)]
		if !ok {
			t.Fatalf("reference missing projected year %d", year)
		}
		sum := 0
		for i := 0; i < 12; i++ {
			sum += got[i]
			if got[i] != pred[i] {
				t.Errorf("BS %d month %d: reference=%d analog=%d", year, i+1, got[i], pred[i])
			}
		}
		if sum != 365 && sum != 366 {
			t.Errorf("BS %d year length %d, want 365 or 366", year, sum)
		}
	}
}
