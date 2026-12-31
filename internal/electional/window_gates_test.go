package electional_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestApplyWindowGatesDropsVishti(t *testing.T) {
	rule := electional.PurposeRule{
		ID:                "buy_home",
		ForbidKaranas:     []string{"Vishti"},
		ForbidYogaQuality: "inauspicious",
	}
	sampler := func(_ context.Context, t time.Time) (electional.AngasAt, error) {
		if t.Hour() == 10 {
			return electional.AngasAt{KaranaName: "Vishti", YogaQuality: "auspicious"}, nil
		}
		return electional.AngasAt{KaranaName: "Bava", YogaQuality: "auspicious"}, nil
	}
	wins := []electional.ScoredWindow{
		{Start: time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), End: time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC), Score: 20},
		{Start: time.Date(2026, 1, 1, 14, 0, 0, 0, time.UTC), End: time.Date(2026, 1, 1, 15, 0, 0, 0, time.UTC), Score: 18},
	}
	out, err := electional.ApplyWindowGates(context.Background(), sampler, wins, rule)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Start.Hour() != 14 {
		t.Fatalf("out=%+v", out)
	}
}

func TestApplyWindowGatesForbidNakshatra(t *testing.T) {
	rule := electional.PurposeRule{ForbidWindowNakshatras: []int{2}}
	sampler := func(_ context.Context, t time.Time) (electional.AngasAt, error) {
		if t.Hour() == 9 {
			return electional.AngasAt{Nakshatra: 2}, nil
		}
		return electional.AngasAt{Nakshatra: 5}, nil
	}
	wins := []electional.ScoredWindow{
		{Start: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC), End: time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)},
		{Start: time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC), End: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)},
	}
	out, err := electional.ApplyWindowGates(context.Background(), sampler, wins, rule)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Start.Hour() != 11 {
		t.Fatalf("out=%+v", out)
	}
}
