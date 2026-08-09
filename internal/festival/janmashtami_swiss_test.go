//go:build cgo && swiss

package festival_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestJanmashtamiDelhi2026Swiss(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Skip(err)
	}
	defer eph.Close()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "data", "festivals"))
	col, err := festival.Load(festival.DefaultRulesPath(root))
	if err != nil {
		t.Fatal(err)
	}
	svc := &festival.Service{Rules: col, Panchang: &panchang.Service{Eph: eph}}
	loc := domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"}

	has := func(date time.Time, id string) bool {
		res, err := svc.Day(context.Background(), festival.DayRequest{
			Location: loc, Date: date, Ayanamsa: ephemeris.AyanamsaLahiri,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range res.Festivals {
			if f.ID == id {
				return true
			}
		}
		return false
	}

	sep4 := time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC)
	if !has(sep4, "krishna-janmashtami") {
		t.Fatal("expected krishna-janmashtami on 2026-09-04")
	}
	if has(time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC), "krishna-janmashtami") {
		t.Fatal("janmashtami should not be on Sep 3")
	}
	if has(time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC), "krishna-janmashtami") {
		t.Fatal("janmashtami should not be on Sep 5")
	}
	if !has(time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC), "dahi-handi") {
		t.Fatal("expected dahi-handi on 2026-09-05 (relative +1)")
	}

	month, err := svc.Month(context.Background(), festival.MonthRequest{
		Location: loc, Year: 2026, Month: time.September, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	hits := 0
	for _, d := range month.Days {
		for _, f := range d.Festivals {
			if f.ID == "krishna-janmashtami" {
				hits++
				if d.Date != "2026-09-04" {
					t.Fatalf("janmashtami on %s", d.Date)
				}
			}
		}
	}
	if hits != 1 {
		t.Fatalf("janmashtami hits=%d in September", hits)
	}
}
