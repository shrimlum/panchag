package bs_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/bs"
)

func TestMonthGrid2083Shrawan(t *testing.T) {
	svc, err := bs.LoadDefault(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	// AD 2026-08-08 = BS 2083-04-23 (Shrawan)
	mv, err := svc.MonthGrid(2083, 4)
	if err != nil {
		t.Fatal(err)
	}
	if mv.Source != "civil" || mv.Scheme != bs.SchemeCivil {
		t.Fatalf("source/scheme %+v", mv)
	}
	if mv.NameEN != "Shrawan" || mv.DaysInMonth != len(mv.Days) || mv.DaysInMonth < 30 {
		t.Fatalf("month meta %+v days=%d", mv, len(mv.Days))
	}
	found := false
	for _, d := range mv.Days {
		if d.AD == "2026-08-08" {
			found = true
			if d.BS.Day != 23 || d.WeekdayEN == "" {
				t.Fatalf("cell %+v", d)
			}
		}
		back, err := svc.ToAD(d.BS)
		if err != nil {
			t.Fatal(err)
		}
		if back.Format("2006-01-02") != d.AD {
			t.Fatalf("round-trip %s vs %s", back.Format("2006-01-02"), d.AD)
		}
	}
	if !found {
		t.Fatal("expected 2026-08-08 in Shrawan 2083")
	}
}

func TestYearOverview2082(t *testing.T) {
	svc, err := bs.LoadDefault(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	yv, err := svc.YearOverview(2082)
	if err != nil {
		t.Fatal(err)
	}
	if len(yv.Months) != 12 {
		t.Fatalf("months=%d", len(yv.Months))
	}
	if yv.Months[0].Month != 1 || yv.Months[0].StartAD == "" || yv.Months[0].EndAD == "" {
		t.Fatalf("baisakh %+v", yv.Months[0])
	}
	// Contiguous: month N end + 1 day = month N+1 start
	for i := 0; i < 11; i++ {
		end, err := svc.ToAD(bs.Date{Year: 2082, Month: i + 1, Day: yv.Months[i].DaysInMonth})
		if err != nil {
			t.Fatal(err)
		}
		nextStart, err := svc.ToAD(bs.Date{Year: 2082, Month: i + 2, Day: 1})
		if err != nil {
			t.Fatal(err)
		}
		if end.AddDate(0, 0, 1).Format("2006-01-02") != nextStart.Format("2006-01-02") {
			t.Fatalf("gap after month %d: end=%s next=%s", i+1, end.Format("2006-01-02"), nextStart.Format("2006-01-02"))
		}
	}
}

func TestMonthGridMissingYear(t *testing.T) {
	svc, err := bs.LoadDefault(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MonthGrid(1999, 1); err == nil {
		t.Fatal("expected error for missing year")
	}
}
