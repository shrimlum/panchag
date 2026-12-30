package electional_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestFindChaturmasBoundsSkipsAdhikaAshadha(t *testing.T) {
	loc := domain.Location{Timezone: "Asia/Kolkata"}
	adhikaSun := time.Date(2015, 6, 28, 0, 0, 0, 0, time.UTC)
	nijaSun := time.Date(2015, 7, 27, 0, 0, 0, 0, time.UTC)
	devutthaniSun := time.Date(2015, 11, 22, 0, 0, 0, 0, time.UTC)
	stub := stubPanchang{byDate: map[string]*panchang.DailyResult{
		"2015-06-28": dailyResultAdhika("2015-06-28", 4, 11, adhikaSun, true),
		"2015-07-27": dailyResultAdhika("2015-07-27", 4, 11, nijaSun, false),
		"2015-11-22": dailyResultAdhika("2015-11-22", 8, 11, devutthaniSun, false),
	}}
	b, err := electional.FindChaturmasBounds(context.Background(), stub, loc, 2015, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Start.Equal(civil(nijaSun)) {
		t.Fatalf("start=%v want nija Ashadha %v", b.Start, nijaSun)
	}
	if !b.End.Equal(civil(devutthaniSun)) {
		t.Fatalf("end=%v want %v", b.End, devutthaniSun)
	}
}

func dailyResultAdhika(date string, month, tithi int, sunrise time.Time, adhika bool) *panchang.DailyResult {
	pd := dailyResult(date, month, tithi, sunrise)
	pd.LunarMonth.Adhika = adhika
	if adhika {
		pd.LunarMonth.Name = "Adhika"
	}
	return pd
}
