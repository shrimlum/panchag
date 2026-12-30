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

func TestUdayaMatchesDailySunriseTithiAndLunarMonth(t *testing.T) {
	svc := &panchang.Service{Eph: fake.New()}
	req := panchang.DailyRequest{
		Location: domain.Location{
			Latitude:  41.14,
			Longitude: -73.26,
			Timezone:  "America/New_York",
		},
		Date:     time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	}
	daily, err := svc.Daily(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	udaya, err := svc.Udaya(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !udaya.Sunrise.Equal(daily.Sunrise) {
		t.Fatalf("sunrise=%v want %v", udaya.Sunrise, daily.Sunrise)
	}
	if udaya.Tithi.Number != daily.Tithi.Number || udaya.Tithi.Paksha != daily.Tithi.Paksha {
		t.Fatalf("tithi=%+v want %+v", udaya.Tithi, daily.Tithi)
	}
	if udaya.LunarMonth.Number != daily.LunarMonth.Number {
		t.Fatalf("lunar_month=%+v want %+v", udaya.LunarMonth, daily.LunarMonth)
	}
}
