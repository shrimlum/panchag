package electional_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
)

func TestLifeDayBirthIsDayOne(t *testing.T) {
	loc, err := domain.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(2026, 8, 1, 14, 0, 0, 0, loc)
	query := time.Date(2026, 8, 11, 9, 0, 0, 0, loc)
	if got := electional.LifeDay(birth, query, loc); got != 11 {
		t.Fatalf("life day=%d want 11", got)
	}
}

func TestLifeDayTwelfth(t *testing.T) {
	loc, err := domain.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(2026, 8, 1, 0, 0, 0, 0, loc)
	query := time.Date(2026, 8, 12, 23, 59, 0, 0, loc)
	if got := electional.LifeDay(birth, query, loc); got != 12 {
		t.Fatalf("life day=%d want 12", got)
	}
}

func TestLifeDayUsesCivilDateInTZ(t *testing.T) {
	// Birth at 23:30 UTC on Aug 1 is Aug 2 in Kathmandu (+5:45).
	utc := time.UTC
	kath, err := domain.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	birthUTC := time.Date(2026, 8, 1, 23, 30, 0, 0, utc)
	query := time.Date(2026, 8, 12, 12, 0, 0, 0, kath)
	// Civil birth in Kathmandu = Aug 2; Aug 12 = day 11.
	if got := electional.LifeDay(birthUTC, query, kath); got != 11 {
		t.Fatalf("life day=%d want 11 (civil Aug 2 birth)", got)
	}
}

func TestLifeDayUTCMidnightNewYorkDST(t *testing.T) {
	ny, err := domain.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	query := time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)
	if got := electional.LifeDay(birth, query, ny); got != 11 {
		t.Fatalf("life day=%d want 11 for UTC civil dates across DST", got)
	}
}

func TestExpectedLifeDayDatesUTCMidnightNewYork(t *testing.T) {
	ny, err := domain.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	dates := electional.ExpectedLifeDayDates(birth, ny, 11, 12)
	if len(dates) != 2 || dates[0] != "2026-06-11" || dates[1] != "2026-06-12" {
		t.Fatalf("dates=%v want [2026-06-11 2026-06-12]", dates)
	}
}

func TestExpectedLifeDayDates(t *testing.T) {
	loc, err := domain.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(2026, 8, 1, 0, 0, 0, 0, loc)
	dates := electional.ExpectedLifeDayDates(birth, loc, 11, 12)
	if len(dates) != 2 {
		t.Fatalf("dates=%v", dates)
	}
	if dates[0] != "2026-08-11" || dates[1] != "2026-08-12" {
		t.Fatalf("dates=%v", dates)
	}
}
