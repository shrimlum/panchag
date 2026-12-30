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

// civil is the UTC-midnight date that ChaturmasBounds stores.
func civil(t time.Time) time.Time { return t.Truncate(24 * time.Hour) }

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
	if !b.Start.Equal(civil(devshayaniSun)) {
		t.Fatalf("start=%v want %v", b.Start, devshayaniSun)
	}
	if !b.End.Equal(civil(devutthaniSun)) {
		t.Fatalf("end=%v want %v", b.End, devutthaniSun)
	}
}

func TestFindChaturmasBoundsSkipsUnrelatedMonths(t *testing.T) {
	loc := domain.Location{Timezone: "Asia/Kolkata"}
	devshayaniSun := time.Date(2026, 7, 25, 0, 30, 0, 0, time.UTC)
	devutthaniSun := time.Date(2026, 11, 20, 0, 30, 0, 0, time.UTC)
	inner := stubPanchang{byDate: map[string]*panchang.DailyResult{
		"2026-07-25": dailyResult("2026-07-25", 4, 11, devshayaniSun),
		"2026-11-19": dailyResult("2026-11-19", 8, 9, devutthaniSun.AddDate(0, 0, -1)),
		"2026-11-20": dailyResult("2026-11-20", 8, 10, devutthaniSun),
		"2026-11-21": dailyResult("2026-11-21", 8, 12, devutthaniSun.AddDate(0, 0, 1)),
	}}
	counter := &countingPanchang{inner: inner}
	if _, err := electional.FindChaturmasBounds(context.Background(), counter, loc, 2026, ephemeris.AyanamsaLahiri); err != nil {
		t.Fatal(err)
	}
	if counter.january != 0 {
		t.Fatalf("scanned %d January days; Chaturmas search should stay near Ashadha and Kartik", counter.january)
	}
	if counter.calls > 250 {
		t.Fatalf("Daily calls=%d want at most 250", counter.calls)
	}
}

type countingPanchang struct {
	inner   stubPanchang
	calls   int
	january int
}

func (c *countingPanchang) Daily(ctx context.Context, req panchang.DailyRequest) (*panchang.DailyResult, error) {
	c.calls++
	if req.Date.Month() == time.January {
		c.january++
	}
	return c.inner.Daily(ctx, req)
}

func TestFindChaturmasBoundsUsesUdayaWhenAvailable(t *testing.T) {
	loc := domain.Location{Timezone: "Asia/Kolkata"}
	devshayaniSun := time.Date(2026, 7, 25, 0, 30, 0, 0, time.UTC)
	devutthaniSun := time.Date(2026, 11, 20, 0, 30, 0, 0, time.UTC)
	inner := stubPanchang{byDate: map[string]*panchang.DailyResult{
		"2026-07-25": dailyResult("2026-07-25", 4, 11, devshayaniSun),
		"2026-11-19": dailyResult("2026-11-19", 8, 9, devutthaniSun.AddDate(0, 0, -1)),
		"2026-11-20": dailyResult("2026-11-20", 8, 10, devutthaniSun),
		"2026-11-21": dailyResult("2026-11-21", 8, 12, devutthaniSun.AddDate(0, 0, 1)),
	}}
	stub := &udayaCountingPanchang{inner: inner}
	b, err := electional.FindChaturmasBounds(context.Background(), stub, loc, 2026, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Start.Equal(civil(devshayaniSun)) || !b.End.Equal(civil(devutthaniSun)) {
		t.Fatalf("bounds=%+v", b)
	}
	if stub.dailyCalls != 0 {
		t.Fatalf("Daily calls=%d want 0 when Udaya is available", stub.dailyCalls)
	}
	if stub.udayaCalls == 0 {
		t.Fatal("expected Udaya scans")
	}
}

type udayaCountingPanchang struct {
	inner      stubPanchang
	dailyCalls int
	udayaCalls int
}

func (s *udayaCountingPanchang) Daily(ctx context.Context, req panchang.DailyRequest) (*panchang.DailyResult, error) {
	s.dailyCalls++
	return s.inner.Daily(ctx, req)
}

func (s *udayaCountingPanchang) Udaya(ctx context.Context, req panchang.DailyRequest) (*panchang.UdayaResult, error) {
	s.udayaCalls++
	pd, err := s.inner.Daily(ctx, req)
	if err != nil {
		return nil, err
	}
	return &panchang.UdayaResult{
		Sunrise:    pd.Sunrise,
		Tithi:      pd.Tithi,
		LunarMonth: pd.LunarMonth,
	}, nil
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
