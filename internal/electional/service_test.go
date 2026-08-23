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

type stubPanchang struct {
	result *panchang.DailyResult
}

func (s stubPanchang) Daily(context.Context, panchang.DailyRequest) (*panchang.DailyResult, error) {
	return s.result, nil
}

func testElectionalService(t *testing.T, panch *panchang.DailyResult) (*electional.Service, *muhurta.Service) {
	t.Helper()
	eph := fake.New()
	muh := &muhurta.Service{Eph: eph}
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	svc := &electional.Service{
		Daily:    muh,
		Panchang: stubPanchang{result: panch},
		Catalog:  cat,
	}
	return svc, muh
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

func TestForChoghadiyaOnlyNoPanchangNeeded(t *testing.T) {
	eph := fake.New()
	muh := &muhurta.Service{Eph: eph}
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	svc := &electional.Service{Daily: muh, Catalog: cat} // no Panchang
	res, err := svc.For(context.Background(), electional.ForRequest{
		Location: domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC),
		Purpose:  "buy_vehicle",
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Eligible {
		t.Fatalf("eligible=%v reasons=%v", res.Eligible, res.GateReasons)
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

func TestMedicalHasCulturalOptionalTag(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("medical")
	if !ok || len(r.Tags) == 0 || r.Tags[0] != "cultural_optional" {
		t.Fatalf("tags=%v", r.Tags)
	}
}
