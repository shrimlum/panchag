package sankranti_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/sankranti"
)

func TestNextIngressMakara(t *testing.T) {
	fe := fake.New()
	// At BaseJD sun at 269° (still Dhanu); +1°/day → crosses 270° (Makara) in ~1 day.
	base := time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC)
	fe.BaseJD = ephemeris.TimeToJulianDay(base)
	fe.SunLon0 = 269.0
	fe.SunSpeed = 1.0
	svc := &sankranti.Service{Eph: fe}

	ing, err := svc.NextIngress(context.Background(), base, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if ing.IntoSign != 10 {
		t.Fatalf("into=%d want 10 Makara; %+v", ing.IntoSign, ing)
	}
	if ing.PrimaryName != "Maghe Sankranti" {
		t.Fatalf("name=%q", ing.PrimaryName)
	}
	// Crossing at lon 270 → ~1 day after base noon-ish; within a few hours of expected.
	elapsed := ing.Time.Sub(base)
	if elapsed < 12*time.Hour || elapsed > 36*time.Hour {
		t.Fatalf("ingress time %v elapsed %v", ing.Time, elapsed)
	}
}

func TestObservesAfterSunsetNextDay(t *testing.T) {
	sunrise := time.Date(2026, 1, 15, 6, 0, 0, 0, time.UTC)
	sunset := time.Date(2026, 1, 15, 18, 0, 0, 0, time.UTC)
	prevSunset := time.Date(2026, 1, 14, 18, 0, 0, 0, time.UTC)
	// Ingress evening of Jan 14 after sunset → observed Jan 15.
	ingress := time.Date(2026, 1, 14, 21, 0, 0, 0, time.UTC)
	if !sankranti.Observes(ingress, sunrise, sunset, prevSunset) {
		t.Fatal("expected Jan 15 to observe after-sunset ingress")
	}
	// Same ingress should not be observed on Jan 14 daytime window.
	sr14 := time.Date(2026, 1, 14, 6, 0, 0, 0, time.UTC)
	ss14 := time.Date(2026, 1, 14, 18, 0, 0, 0, time.UTC)
	prev13 := time.Date(2026, 1, 13, 18, 0, 0, 0, time.UTC)
	if sankranti.Observes(ingress, sr14, ss14, prev13) {
		t.Fatal("Jan 14 should not observe after-sunset ingress")
	}
}

func TestDayInfoMagheIsSankrantiDay(t *testing.T) {
	fe := fake.New()
	base := time.Date(2026, 1, 14, 12, 0, 0, 0, time.UTC)
	fe.BaseJD = ephemeris.TimeToJulianDay(base)
	fe.SunLon0 = 269.5
	fe.SunSpeed = 1.0
	// Sunrise ~06:00, day length 12h → sunset ~18:00 UTC relative to BaseJD noon.
	fe.SunriseOffsetDays = -0.25
	fe.DayLengthDays = 0.5

	svc := &sankranti.Service{Eph: fe}
	loc := domain.Location{Latitude: 27.7, Longitude: 85.3, Timezone: "UTC"}

	// Ingress ~0.5 day after base noon = ~2026-01-15 00:00 UTC — after Jan 14 sunset, before Jan 15 sunrise
	// → Maghe observed on Jan 15.
	date := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	info, err := svc.DayInfoForLocation(context.Background(), loc, ephemeris.AyanamsaLahiri, date)
	if err != nil {
		t.Fatal(err)
	}
	if !info.SolarMonth.IsSankrantiDay {
		t.Fatalf("want sankranti day; got %+v", info.SolarMonth)
	}
	if info.SolarMonth.Number != 10 || info.SolarMonth.Day != 1 {
		t.Fatalf("want Magh day 1; got num=%d day=%d name=%s", info.SolarMonth.Number, info.SolarMonth.Day, info.SolarMonth.NameEN)
	}
	if info.SolarMonth.Sankranti.PrimaryName != "Maghe Sankranti" {
		t.Fatalf("sankranti=%+v", info.SolarMonth.Sankranti)
	}
}
