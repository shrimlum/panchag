package electional_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

type stubPanchang struct {
	byDate map[string]*panchang.DailyResult
}

func (s stubPanchang) Daily(_ context.Context, req panchang.DailyRequest) (*panchang.DailyResult, error) {
	key := req.Date.Format("2006-01-02")
	if pd, ok := s.byDate[key]; ok {
		return pd, nil
	}
	return &panchang.DailyResult{Date: key}, nil
}

func dailyResult(date string, month, tithi int, sunrise time.Time) *panchang.DailyResult {
	paksha := "Shukla"
	if tithi >= 16 {
		paksha = "Krishna"
	}
	return &panchang.DailyResult{
		Date:    date,
		Sunrise: sunrise,
		Tithi:   anga.Tithi{Number: tithi, Paksha: paksha, Name: "t"},
		LunarMonth: anga.LunarMonth{
			Number: month,
			Name:   "m",
		},
	}
}

func TestFindChaturmasBoundsKshayaEkadashi(t *testing.T) {
	loc := domain.Location{Timezone: "Asia/Kolkata"}
	devshayaniSun := time.Date(2026, 7, 25, 0, 30, 0, 0, time.UTC)
	devutthaniSun := time.Date(2026, 11, 20, 0, 30, 0, 0, time.UTC)
	stub := stubPanchang{byDate: map[string]*panchang.DailyResult{
		"2026-07-25": dailyResult("2026-07-25", 4, 11, devshayaniSun),
		"2026-11-19": dailyResult("2026-11-19", 8, 9, devutthaniSun.AddDate(0, 0, -1)),
		"2026-11-20": dailyResult("2026-11-20", 8, 10, devutthaniSun),
		"2026-11-21": dailyResult("2026-11-21", 8, 12, devutthaniSun.AddDate(0, 0, 1)),
	}}
	b, err := electional.FindChaturmasBounds(context.Background(), stub, loc, 2026, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Start.Equal(devshayaniSun) {
		t.Fatalf("start=%v want %v", b.Start, devshayaniSun)
	}
	if !b.End.Equal(devutthaniSun) {
		t.Fatalf("end=%v want %v", b.End, devutthaniSun)
	}
}

func TestInChaturmas(t *testing.T) {
	start := time.Date(2026, 7, 25, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	b := electional.ChaturmasBounds{Start: start, End: end}
	if !electional.InChaturmas(start, b) {
		t.Fatal("start should be in chaturmas")
	}
	if electional.InChaturmas(end, b) {
		t.Fatal("end is exclusive")
	}
	if !electional.InChaturmas(end.Add(-time.Hour), b) {
		t.Fatal("day before end should be in chaturmas")
	}
}
