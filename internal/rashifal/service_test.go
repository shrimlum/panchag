package rashifal

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestServiceDaily(t *testing.T) {
	svc := &Service{Eph: fake.New()}
	res, err := svc.Daily(context.Background(), Request{
		Location: domain.Location{Latitude: 27.71, Longitude: 85.32, Timezone: "Asia/Kathmandu"},
		Date:     time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Period != PeriodDay || res.Scheme != SchemeMoonSignGocharaV2 {
		t.Fatalf("%+v", res)
	}
	if res.ScoreGuide.Scheme != SchemeMoonSignGocharaV2 || len(res.ScoreGuide.RulesEN) == 0 {
		t.Fatalf("score_guide=%+v", res.ScoreGuide)
	}
	if res.Date != "2026-09-06" {
		t.Fatalf("date=%s", res.Date)
	}
	if len(res.Signs) != 12 {
		t.Fatalf("signs=%d", len(res.Signs))
	}
	if res.Signs[0].ScoreExplainEN == "" || res.Signs[0].Sectors.Positive == nil {
		t.Fatalf("sign0=%+v", res.Signs[0])
	}
	if res.Transit.MoonRashi < 1 || res.Transit.MoonRashi > 12 {
		t.Fatalf("moon_rashi=%d", res.Transit.MoonRashi)
	}
	if res.Sunrise.IsZero() {
		t.Fatal("sunrise")
	}
}

func TestServiceWeeklyFilter(t *testing.T) {
	svc := &Service{Eph: fake.New()}
	res, err := svc.Weekly(context.Background(), Request{
		Location: domain.Location{Latitude: 27.71, Longitude: 85.32, Timezone: "Asia/Kathmandu"},
		Date:     time.Date(2026, 9, 9, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
		Rashi:    3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Period != PeriodWeek || res.SampleCount != 7 {
		t.Fatalf("%+v", res)
	}
	if res.From != "2026-09-07" || res.To != "2026-09-13" {
		t.Fatalf("from=%s to=%s", res.From, res.To)
	}
	if len(res.Signs) != 1 || res.Signs[0].Rashi != 3 {
		t.Fatalf("%+v", res.Signs)
	}
}

func TestServiceMonthlyYearly(t *testing.T) {
	svc := &Service{Eph: fake.New()}
	loc := domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"}
	m, err := svc.Monthly(context.Background(), Request{
		Location: loc, Year: 2026, Month: time.September, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if m.Period != PeriodMonth || m.SampleCount < 10 {
		t.Fatalf("%+v", m)
	}
	if len(m.Signs) != 12 {
		t.Fatalf("signs=%d", len(m.Signs))
	}
	y, err := svc.Yearly(context.Background(), Request{
		Location: loc, Year: 2026, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if y.Period != PeriodYear || y.SampleCount != 12 {
		t.Fatalf("%+v", y)
	}
	if y.From != "2026-01-01" || y.To != "2026-12-31" {
		t.Fatalf("from=%s to=%s", y.From, y.To)
	}
}
