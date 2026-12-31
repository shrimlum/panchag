package bs_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/bs"
)

// Official civil month lengths derived from Nepal Gazette Saturday lists
// (MoHA public-holiday notices) for years NPNS has already published.
var officialCivilMonths = map[int][12]int{
	2081: {31, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31},
	2082: {31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30},
	2083: {31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30},
}

func TestOfficialCivilMonthLengths2081to2083(t *testing.T) {
	svc, err := bs.LoadDefault(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for year, want := range officialCivilMonths {
		yv, err := svc.YearOverview(year)
		if err != nil {
			t.Fatalf("year %d: %v", year, err)
		}
		if len(yv.Months) != 12 {
			t.Fatalf("year %d months=%d", year, len(yv.Months))
		}
		for i, m := range yv.Months {
			if m.DaysInMonth != want[i] {
				t.Errorf("BS %d month %d: days=%d want %d", year, i+1, m.DaysInMonth, want[i])
			}
		}
	}
}

func TestOfficialCivilConversions2081to2083(t *testing.T) {
	svc, err := bs.LoadDefault(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		ad               string
		year, month, day int
	}{
		{"2024-04-13", 2081, 1, 1},  // Baisakh 1, Saturday (Gazette 2081)
		{"2025-04-14", 2082, 1, 1},  // Baisakh 1, Monday (Gazette 2082)
		{"2026-04-14", 2083, 1, 1},  // Baisakh 1, Tuesday (Gazette 2083)
		{"2026-10-17", 2083, 6, 31}, // Ashwin 31 is a Saturday in 2083
		{"2026-10-18", 2083, 7, 1},  // Kartik 1
		{"2026-12-03", 2083, 8, 17}, // Gazette: 3 Dec = 17 Mangsir
		{"2026-12-25", 2083, 9, 10}, // Gazette: 25 Dec = 10 Poush
		{"2026-12-31", 2083, 9, 16},
		{"2027-03-08", 2083, 11, 24}, // Gazette: 8 Mar = 24 Falgun
		{"2027-04-13", 2083, 12, 30},
	}
	for _, tc := range cases {
		ad, err := time.ParseInLocation("2006-01-02", tc.ad, time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		got, err := svc.FromAD(ad)
		if err != nil {
			t.Fatalf("FromAD(%s): %v", tc.ad, err)
		}
		if got.Year != tc.year || got.Month != tc.month || got.Day != tc.day {
			t.Errorf("FromAD(%s)=%d-%02d-%02d want %d-%02d-%02d",
				tc.ad, got.Year, got.Month, got.Day, tc.year, tc.month, tc.day)
		}
		back, err := svc.ToAD(bs.Date{Year: tc.year, Month: tc.month, Day: tc.day})
		if err != nil {
			t.Fatalf("ToAD(%d-%02d-%02d): %v", tc.year, tc.month, tc.day, err)
		}
		if back.Format("2006-01-02") != tc.ad {
			t.Errorf("ToAD(%d-%02d-%02d)=%s want %s",
				tc.year, tc.month, tc.day, back.Format("2006-01-02"), tc.ad)
		}
	}

	if _, err := svc.ToAD(bs.Date{Year: 2083, Month: 8, Day: 30}); err == nil {
		t.Fatal("expected Mangsir 30 2083 to be out of range")
	}
}
