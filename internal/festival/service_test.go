package festival_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
)

func rulesDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "data", "festivals"))
}

func TestServiceDay(t *testing.T) {
	col := loadCatalog(t)
	// Force fake Moon/Sun so sunrise tithi is Shukla Ekadashi (elong ~ 11*12 = 132).
	fe := fake.New()
	fe.SunLon0 = 0
	fe.MoonLon0 = 126 // elong 126° → floor(126/12)+1 = 11 Shukla Ekadashi
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	svc := &festival.Service{
		Rules:    col,
		Panchang: &panchang.Service{Eph: fe},
	}
	res, err := svc.Day(context.Background(), festival.DayRequest{
		Location: domain.Location{Latitude: 28.6, Longitude: 77.2, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	foundSmarta, foundVaishnava := false, false
	for _, f := range res.Festivals {
		if f.ID == "ekadashi-shukla" {
			foundSmarta = true
		}
		if f.ID == "ekadashi-shukla-vaishnava" {
			foundVaishnava = true
		}
	}
	if !foundSmarta || !foundVaishnava {
		t.Fatalf("want both Smarta and Vaishnava; festivals=%+v", res.Festivals)
	}
}

func TestServiceMonth(t *testing.T) {
	col := loadCatalog(t)
	fe := fake.New()
	fe.SunLon0 = 0
	fe.MoonLon0 = 126
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	svc := &festival.Service{
		Rules:    col,
		Panchang: &panchang.Service{Eph: fe},
	}
	res, err := svc.Month(context.Background(), festival.MonthRequest{
		Location: domain.Location{Latitude: 28.6, Longitude: 77.2, Timezone: "Asia/Kolkata"},
		Year:     2026,
		Month:    time.August,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Year != 2026 || res.Month != 8 || len(res.Days) != 31 {
		t.Fatalf("year=%d month=%d days=%d", res.Year, res.Month, len(res.Days))
	}
	// Fixed elong → every day is Shukla Ekadashi under this fake.
	hits := 0
	for _, d := range res.Days {
		for _, f := range d.Festivals {
			if f.ID == "ekadashi-shukla" {
				hits++
			}
		}
	}
	if hits != 31 {
		t.Fatalf("ekadashi hits=%d want 31", hits)
	}
}

func TestServiceMonthInvalid(t *testing.T) {
	svc := &festival.Service{
		Rules:    loadCatalog(t),
		Panchang: &panchang.Service{Eph: fake.New()},
	}
	_, err := svc.Month(context.Background(), festival.MonthRequest{Year: 2026, Month: 13})
	if err == nil {
		t.Fatal("expected invalid month error")
	}
}

func TestServiceDayRelative(t *testing.T) {
	col := festival.NewCollection()
	mustAdd(t, col, festival.Rule{
		ID: "holi-holika-test",
		Timing: festival.Timing{
			MonthType: "lunar_month", MonthNumber: 0,
			AngaType: "tithi", AngaNumber: 15, Kaala: "सूर्योदयः", Priority: "puurvaviddha",
		},
		Names: map[string][]string{"en": {"Holi Test"}},
	})
	mustAdd(t, col, festival.Rule{
		ID: "holi-color-test",
		Timing: festival.Timing{
			AnchorFestivalID: "holi-holika-test", Offset: 1, Priority: "puurvaviddha",
		},
		Names: map[string][]string{"en": {"Holi Color Test"}},
	})
	fe := fake.New()
	fe.SunLon0 = 0
	fe.MoonLon0 = 168 // elong 168° → tithi 15 Purnima
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	svc := &festival.Service{Rules: col, Panchang: &panchang.Service{Eph: fe}}
	res, err := svc.Day(context.Background(), festival.DayRequest{
		Location: domain.Location{Latitude: 28.6, Longitude: 77.2, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, f := range res.Festivals {
		ids[f.ID] = true
	}
	if !ids["holi-holika-test"] {
		t.Fatalf("missing anchor %+v", res.Festivals)
	}
	if !ids["holi-color-test"] {
		t.Fatalf("missing relative %+v", res.Festivals)
	}
}

func mustAdd(t *testing.T, c *festival.Collection, r festival.Rule) {
	t.Helper()
	if err := c.Add(r); err != nil {
		t.Fatal(err)
	}
}
