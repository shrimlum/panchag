package panchang_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestDailyCacheKeyCoordRounding(t *testing.T) {
	date := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	k1 := panchang.DailyCacheKey(panchang.DailyRequest{
		Location: domain.Location{Latitude: 27.7172001, Longitude: 85.3240001, Timezone: "Asia/Kathmandu"},
		Date:     date,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	k2 := panchang.DailyCacheKey(panchang.DailyRequest{
		Location: domain.Location{Latitude: 27.7172004, Longitude: 85.3240004, Timezone: "Asia/Kathmandu"},
		Date:     date,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if k1 != k2 {
		t.Fatalf("%q vs %q", k1, k2)
	}
}

func TestDailyCacheKeyIncludesAltitude(t *testing.T) {
	date := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	base := panchang.DailyRequest{
		Location: domain.Location{Latitude: 27.7172, Longitude: 85.324, Timezone: "Asia/Kathmandu"},
		Date:     date,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	}
	high := base
	high.Location.Altitude = 1400
	if panchang.DailyCacheKey(base) == panchang.DailyCacheKey(high) {
		t.Fatal("altitude must change the daily cache key")
	}
}
