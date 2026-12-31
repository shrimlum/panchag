//go:build cgo && swiss

package festival_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
)

// TestVaishnavaEkadashiSwissParallel asserts Smarta and Vaishnava monthly IDs
// both appear (never replace). When civil days diverge, each school keeps its day.
func TestVaishnavaEkadashiSwissParallel(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Skip(err)
	}
	defer eph.Close()

	col := loadCatalog(t)
	svc := &festival.Service{Rules: col, Panchang: &panchang.Service{Eph: eph}}
	loc := domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"}

	month, err := svc.Month(context.Background(), festival.MonthRequest{
		Location: loc, Year: 2026, Month: time.August, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	var smartaDays, vaishnavaDays []string
	for _, d := range month.Days {
		for _, f := range d.Festivals {
			switch f.ID {
			case "ekadashi-shukla":
				smartaDays = append(smartaDays, d.Date)
			case "ekadashi-shukla-vaishnava":
				vaishnavaDays = append(vaishnavaDays, d.Date)
			}
		}
	}
	if len(smartaDays) == 0 {
		t.Fatal("expected Smarta ekadashi-shukla in August 2026 Delhi")
	}
	if len(vaishnavaDays) == 0 {
		t.Fatal("expected Vaishnava ekadashi-shukla-vaishnava in August 2026 Delhi")
	}
	t.Logf("smarta=%v vaishnava=%v", smartaDays, vaishnavaDays)

	// Parallel contract: both school IDs exist in the month (display both).
	smartaSet := map[string]bool{}
	for _, d := range smartaDays {
		smartaSet[d] = true
	}
	for _, d := range vaishnavaDays {
		if smartaSet[d] {
			return // same-day overlap is fine
		}
	}
	// Diverged: ensure Vaishnava day is adjacent to some Smarta day (±1).
	for _, vd := range vaishnavaDays {
		vt, _ := time.Parse("2006-01-02", vd)
		ok := false
		for _, sd := range smartaDays {
			st, _ := time.Parse("2006-01-02", sd)
			diff := vt.Sub(st)
			if diff < 0 {
				diff = -diff
			}
			if diff <= 24*time.Hour {
				ok = true
				break
			}
		}
		if !ok {
			t.Fatalf("vaishnava day %s not within 1 day of any smarta %v", vd, smartaDays)
		}
	}
}
