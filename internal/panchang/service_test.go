package panchang_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestDailyWithFake(t *testing.T) {
	svc := &panchang.Service{Eph: fake.New()}
	res, err := svc.Daily(context.Background(), panchang.DailyRequest{
		Location: domain.Location{
			Latitude:  41.14,
			Longitude: -73.26,
			Timezone:  "America/New_York",
		},
		Date:     time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Date != "2026-08-05" {
		t.Fatalf("date=%s", res.Date)
	}
	if res.Tithi.Name == "" || res.Nakshatra.Name == "" {
		t.Fatalf("angas missing: %+v", res)
	}
	if len(res.Planets) != 9 {
		t.Fatalf("planets=%d", len(res.Planets))
	}
	if len(res.Muhurtas) < 6 {
		t.Fatalf("muhurtas=%d", len(res.Muhurtas))
	}
	if len(res.Yogas) == 0 && len(res.DayFlags) == 0 {
		t.Fatal("expected yogas or day_flags")
	}
	if res.Moonrise == nil || res.Moonset == nil {
		t.Fatal("expected moonrise/moonset")
	}
	if !res.Sunset.After(res.Sunrise) {
		t.Fatalf("sunrise/sunset order")
	}
	if res.SolarMonth.Number < 1 || res.SolarMonth.Number > 12 {
		t.Fatalf("solar_month=%+v", res.SolarMonth)
	}
	if res.SolarMonth.Sankranti.IntoSign == 0 || res.SolarMonth.Scheme == "" {
		t.Fatalf("solar_month sankranti missing: %+v", res.SolarMonth)
	}
}
