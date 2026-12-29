package holika_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/holika"
)

func night() (sunset, nextSR, pradosh, midnight time.Time) {
	sunset = time.Date(2027, 3, 21, 18, 0, 0, 0, time.UTC)
	nextSR = time.Date(2027, 3, 22, 6, 0, 0, 0, time.UTC)
	pradosh = sunset.Add(12 * time.Minute)
	midnight = holika.HinduMidnight(sunset, nextSR)
	return
}

func TestChooseMuhurtaBhadraAlreadyOver(t *testing.T) {
	sunset, nextSR, pradosh, _ := night()
	res, ok := holika.ChooseMuhurta(holika.Input{
		Sunset: sunset, NextSunrise: nextSR, Pradosh: pradosh,
		PurnimaActiveAtPradosh: true,
		BhadraStart:            sunset.Add(-3 * time.Hour),
		BhadraEnd:              sunset.Add(-time.Hour),
	})
	if !ok || res.Reason != holika.ReasonBhadraOver {
		t.Fatalf("%+v ok=%v", res, ok)
	}
	if !res.Muhurta.Start.Equal(pradosh) {
		t.Fatalf("start=%v", res.Muhurta.Start)
	}
}

func TestChooseMuhurtaAfterBhadraBeforeMidnight(t *testing.T) {
	sunset, nextSR, pradosh, midnight := night()
	bhadraEnd := midnight.Add(-2 * time.Hour)
	res, ok := holika.ChooseMuhurta(holika.Input{
		Sunset: sunset, NextSunrise: nextSR, Pradosh: pradosh,
		PurnimaActiveAtPradosh: true,
		BhadraStart:            sunset.Add(-time.Hour),
		BhadraEnd:              bhadraEnd,
	})
	if !ok || res.Reason != holika.ReasonAfterBhadra {
		t.Fatalf("%+v ok=%v", res, ok)
	}
	if !res.Muhurta.Start.Equal(bhadraEnd) {
		t.Fatalf("start=%v want %v", res.Muhurta.Start, bhadraEnd)
	}
}

func TestChooseMuhurtaPunchhaWhenBhadraPastMidnight(t *testing.T) {
	sunset, nextSR, pradosh, midnight := night()
	punchha := domain.Interval{
		Start: pradosh.Add(30 * time.Minute),
		End:   midnight.Add(-30 * time.Minute),
	}
	res, ok := holika.ChooseMuhurta(holika.Input{
		Sunset: sunset, NextSunrise: nextSR, Pradosh: pradosh,
		PurnimaActiveAtPradosh: true,
		BhadraStart:            sunset.Add(-time.Hour),
		BhadraEnd:              midnight.Add(2 * time.Hour),
		Punchha:                punchha,
		Mukha: domain.Interval{
			Start: punchha.End,
			End:   midnight.Add(3 * time.Hour),
		},
	})
	if !ok || res.Reason != holika.ReasonPunchha {
		t.Fatalf("%+v ok=%v", res, ok)
	}
	if res.Muhurta.Start.Before(pradosh) {
		t.Fatalf("muhurta starts before pradosh: %v", res.Muhurta)
	}
	if res.Muhurta.End.After(midnight) {
		t.Fatalf("muhurta ends after midnight: %v", res.Muhurta)
	}
	if res.Muhurta.Start.Before(punchha.Start) {
		t.Fatalf("muhurta starts before punchha: %v", res.Muhurta)
	}
}

func TestChooseMuhurtaPradoshFallbackWithoutPunchhaInWindow(t *testing.T) {
	sunset, nextSR, pradosh, midnight := night()
	// Punchha entirely before Pradosh.
	punchha := domain.Interval{
		Start: sunset.Add(-2 * time.Hour),
		End:   sunset.Add(-time.Hour),
	}
	res, ok := holika.ChooseMuhurta(holika.Input{
		Sunset: sunset, NextSunrise: nextSR, Pradosh: pradosh,
		PurnimaActiveAtPradosh: true,
		BhadraStart:            sunset.Add(-time.Hour),
		BhadraEnd:              midnight.Add(time.Hour),
		Punchha:                punchha,
	})
	if !ok || res.Reason != holika.ReasonPradoshFallback {
		t.Fatalf("%+v ok=%v", res, ok)
	}
	if !res.Muhurta.Start.Equal(pradosh) {
		t.Fatalf("start=%v", res.Muhurta.Start)
	}
}

func TestChooseMuhurtaRequiresPurnima(t *testing.T) {
	sunset, nextSR, pradosh, _ := night()
	if _, ok := holika.ChooseMuhurta(holika.Input{
		Sunset: sunset, NextSunrise: nextSR, Pradosh: pradosh,
		PurnimaActiveAtPradosh: false,
	}); ok {
		t.Fatal("expected false without Purnima")
	}
}

func TestObservesCivilDay(t *testing.T) {
	sunrise := time.Date(2027, 3, 21, 6, 0, 0, 0, time.UTC)
	next := time.Date(2027, 3, 22, 6, 0, 0, 0, time.UTC)
	muhurta := time.Date(2027, 3, 21, 20, 0, 0, 0, time.UTC)
	if !holika.ObservesCivilDay(sunrise, next, muhurta) {
		t.Fatal("expected observe")
	}
	if holika.ObservesCivilDay(sunrise, next, next) {
		t.Fatal("next sunrise is next civil day")
	}
}
