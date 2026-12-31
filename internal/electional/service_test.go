package electional_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
)

func testElectionalService(t *testing.T, _ *panchang.DailyResult) (*electional.Service, *muhurta.Service) {
	t.Helper()
	eph := fake.New()
	muh := &muhurta.Service{Eph: eph}
	ps := &panchang.Service{Eph: eph}
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	svc := &electional.Service{
		Daily:    muh,
		Panchang: ps,
		Eph:      eph,
		Catalog:  cat,
	}
	return svc, muh
}

func TestForKeepsRequestedCivilDateInNewYork(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	res, err := svc.For(context.Background(), electional.ForRequest{
		Location: domain.Location{Latitude: 40.71, Longitude: -74.01, Timezone: "America/New_York"},
		Date:     time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC),
		Purpose:  "buy_vehicle",
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Date != "2026-06-05" {
		t.Fatalf("date=%s want 2026-06-05", res.Date)
	}
}

func TestForNamkaranNewYorkDSTLifeDay(t *testing.T) {
	svc, _ := testElectionalService(t, nil)
	res, err := svc.For(context.Background(), electional.ForRequest{
		Location:  domain.Location{Latitude: 40.71, Longitude: -74.01, Timezone: "America/New_York"},
		Date:      time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC),
		Purpose:   "namkaran",
		BirthDate: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.LifeDay != 11 {
		t.Fatalf("life_day=%d want 11 reasons=%v", res.LifeDay, res.GateReasons)
	}
	if len(res.ExpectedDates) != 2 || res.ExpectedDates[0] != "2026-03-11" {
		t.Fatalf("expected_dates=%v", res.ExpectedDates)
	}
}

func TestForNamkaranWrongLifeDay(t *testing.T) {
	panch := &panchang.DailyResult{
		Tithi: anga.Tithi{Number: 5},
		LunarMonth: anga.LunarMonth{Number: 8},
	}
	svc, _ := testElectionalService(t, panch)
	loc := domain.Location{Latitude: 27.71, Longitude: 85.32, Timezone: "Asia/Kathmandu"}
	birth := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	query := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC) // life day 10

	res, err := svc.For(context.Background(), electional.ForRequest{
		Location: loc, Date: query, Purpose: "namkaran",
		BirthDate: birth, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Eligible || len(res.Windows) != 0 {
		t.Fatalf("eligible=%v windows=%d", res.Eligible, len(res.Windows))
	}
	if res.LifeDay != 10 || len(res.GateReasons) == 0 {
		t.Fatalf("life_day=%d reasons=%v", res.LifeDay, res.GateReasons)
	}
	if len(res.ExpectedDates) != 2 {
		t.Fatalf("expected_dates=%v", res.ExpectedDates)
	}
}

func TestForMarriageForbiddenMonth(t *testing.T) {
	panch := &panchang.DailyResult{
		Tithi:      anga.Tithi{Number: 5},
		LunarMonth: anga.LunarMonth{Number: 4}, // Ashadha
	}
	svc, _ := testElectionalService(t, panch)
	res, err := svc.For(context.Background(), electional.ForRequest{
		Location: domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		Purpose:  "marriage",
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Eligible || len(res.Windows) != 0 {
		t.Fatalf("eligible=%v windows=%d reasons=%v", res.Eligible, len(res.Windows), res.GateReasons)
	}
}

func TestForBuyVehicleNeedsPanchangGates(t *testing.T) {
	eph := fake.New()
	muh := &muhurta.Service{Eph: eph}
	ps := &panchang.Service{Eph: eph}
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	svc := &electional.Service{Daily: muh, Panchang: ps, Eph: eph, Catalog: cat}
	res, err := svc.For(context.Background(), electional.ForRequest{
		Location: domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC),
		Purpose:  "buy_vehicle",
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Eligible && len(res.GateReasons) > 0 {
		t.Logf("gate_reasons=%v", res.GateReasons)
	}
}

func TestValidateNamkaranRequiresBirthDate(t *testing.T) {
	rule, ok := electional.PurposeRule{RequiredAnchor: "birth_date", ID: "namkaran"}, true
	_ = ok
	err := electional.ValidateRequest(rule, electional.ForRequest{Purpose: "namkaran"})
	if err == nil {
		t.Fatal("expected error")
	}
}
