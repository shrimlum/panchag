package bs_test

import (
	"strconv"
	"testing"

	"github.com/shrimlum/panchang/internal/bs"
)

func TestForecastCalendarPinsCivil(t *testing.T) {
	root := repoRoot(t)
	astro, err := bs.LoadCalendarJSON(bs.DefaultGeneratedPath(root))
	if err != nil {
		t.Skip(err)
	}
	civil, err := bs.LoadCalendarJSON(bs.DefaultCivilPath(root))
	if err != nil {
		t.Fatal(err)
	}
	book := bs.ComputeAdjustments(astro, civil)
	fc, err := bs.ForecastCalendar(astro, civil, book)
	if err != nil {
		t.Fatal(err)
	}
	if fc.Scheme != bs.SchemeForecast {
		t.Fatalf("scheme=%s", fc.Scheme)
	}
	// Pinned civil year must match civil lengths exactly.
	for yStr, civM := range civil.Years {
		got := fc.Years[yStr]
		if len(got) != 12 {
			t.Fatalf("missing year %s", yStr)
		}
		for i := 0; i < 12; i++ {
			if got[i] != civM[i] {
				t.Fatalf("year %s month %d: forecast=%d civil=%d", yStr, i+1, got[i], civM[i])
			}
		}
		y, _ := strconv.Atoi(yStr)
		if src := bs.YearSource(fc, civil, y); src != bs.SchemeCivil {
			t.Fatalf("YearSource(%d)=%s want civil", y, src)
		}
	}
}
