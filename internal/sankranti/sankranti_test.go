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

func TestObservesAfterSunsetSameCivilDate(t *testing.T) {
	// Non-Makara (e.g. Mesha): Drik lists the local civil Y-M-D of the ingress moment
	// (Chicago Mesha 2026-04-13 ~11pm stays Apr 13).
	day14 := time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC)
	day15 := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	ingress := time.Date(2026, 1, 14, 21, 0, 0, 0, time.UTC)
	if !sankranti.Observes(ingress, day14) {
		t.Fatal("expected Jan 14 to observe after-sunset same-date ingress")
	}
	if sankranti.Observes(ingress, day15) {
		t.Fatal("Jan 15 should not observe an ingress still on Jan 14 civil date")
	}
}

func TestObservesMakaraAfterSunsetNextSunrise(t *testing.T) {
	// Drik Makara: if transit is after sunset, Observation Date is the next sunrise day
	// (KTM 2027: moment 9:29 PM Jan 14 → observe Jan 15).
	sunrise14 := time.Date(2027, 1, 14, 6, 56, 0, 0, time.UTC)
	sunset14 := time.Date(2027, 1, 14, 17, 29, 0, 0, time.UTC)
	sunrise15 := time.Date(2027, 1, 15, 6, 56, 0, 0, time.UTC)
	sunset15 := time.Date(2027, 1, 15, 17, 30, 0, 0, time.UTC)
	prevSunset13 := time.Date(2027, 1, 13, 17, 28, 0, 0, time.UTC)
	ingress := time.Date(2027, 1, 14, 21, 29, 0, 0, time.UTC) // after sunset

	w14 := sankranti.DayWindows{Sunrise: sunrise14, Sunset: sunset14, NextSunrise: sunrise15, PrevSunset: prevSunset13}
	w15 := sankranti.DayWindows{Sunrise: sunrise15, Sunset: sunset15, NextSunrise: sunrise15.Add(24 * time.Hour), PrevSunset: sunset14}

	if sankranti.ObservesMakara(ingress, w14) {
		t.Fatal("Jan 14 must not observe after-sunset Makara (Punya postponed)")
	}
	if !sankranti.ObservesMakara(ingress, w15) {
		t.Fatal("Jan 15 must observe Makara that fell after sunset on Jan 14")
	}

	// Daytime Makara stays on the same civil day.
	daytime := time.Date(2027, 1, 14, 12, 0, 0, 0, time.UTC)
	if !sankranti.ObservesMakara(daytime, w14) {
		t.Fatal("daytime Makara should observe on Jan 14")
	}
	if sankranti.ObservesMakara(daytime, w15) {
		t.Fatal("daytime Makara must not also fire on Jan 15")
	}
}

func TestObservesAfterMidnightNextCivilDate(t *testing.T) {
	day14 := time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC)
	day15 := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	ingress := time.Date(2026, 1, 15, 1, 0, 0, 0, time.UTC) // after midnight
	if !sankranti.Observes(ingress, day15) {
		t.Fatal("expected Jan 15 to observe post-midnight ingress")
	}
	if sankranti.Observes(ingress, day14) {
		t.Fatal("Jan 14 should not observe a Jan 15 civil-date ingress")
	}
}

func TestObservesChicagoMeshaLocalCivilDate(t *testing.T) {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	// Drik Chicago Mesha 2026: moment ~11:09 PM Apr 13 → listed Apr 13.
	day13 := time.Date(2026, 4, 13, 0, 0, 0, 0, loc)
	day14 := time.Date(2026, 4, 14, 0, 0, 0, 0, loc)
	ingress := time.Date(2026, 4, 13, 23, 9, 0, 0, loc)
	if !sankranti.Observes(ingress, day13) {
		t.Fatal("expected Apr 13 to observe 11:09 PM ingress")
	}
	if sankranti.Observes(ingress, day14) {
		t.Fatal("Apr 14 must not observe an Apr 13 local ingress")
	}
}

func TestDayInfoDaytimeSankranti(t *testing.T) {
	fe := fake.New()
	// Base noon already past Makara (270°); prior ingress is daytime on Jan 14.
	base := time.Date(2026, 1, 14, 12, 0, 0, 0, time.UTC)
	fe.BaseJD = ephemeris.TimeToJulianDay(base)
	fe.SunLon0 = 270.4
	fe.SunSpeed = 1.0
	fe.SunriseOffsetDays = -0.25
	fe.DayLengthDays = 0.5

	svc := &sankranti.Service{Eph: fe}
	loc := domain.Location{Latitude: 27.7, Longitude: 85.3, Timezone: "UTC"}
	date := time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC)
	info, err := svc.DayInfoForLocation(context.Background(), loc, ephemeris.AyanamsaLahiri, date)
	if err != nil {
		t.Fatal(err)
	}
	if !info.SolarMonth.IsSankrantiDay {
		t.Fatalf("want sankranti day; got %+v", info.SolarMonth)
	}
	if info.SolarMonth.Number != 10 || info.SolarMonth.Day != 1 {
		t.Fatalf("want Magh day 1; got num=%d day=%d", info.SolarMonth.Number, info.SolarMonth.Day)
	}
}
