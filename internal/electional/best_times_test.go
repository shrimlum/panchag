package electional_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestBestTimesTop3(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(time.Hour), Score: 30, Choghadiya: "Amrit"},
		{Start: base, End: base.Add(time.Hour), Score: 29, Choghadiya: "Shubh"},
		{Start: base, End: base.Add(time.Hour), Score: 28, Choghadiya: "Labh"},
		{Start: base, End: base.Add(time.Hour), Score: 10, Choghadiya: "Chal"},
	}
	out := electional.BestTimes(wins, 3)
	if len(out) != 3 {
		t.Fatalf("len=%d", len(out))
	}
}

func TestBestTimesScoreThreshold(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(time.Hour), Score: 100},
		{Start: base, End: base.Add(time.Hour), Score: 70},
		{Start: base, End: base.Add(time.Hour), Score: 50},
	}
	out := electional.BestTimes(wins, 3)
	if len(out) != 1 {
		t.Fatalf("len=%d want 1 (50 below 80%% of top)", len(out))
	}
}
