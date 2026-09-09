package muhurta_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestDailyCacheKeyCoordRounding(t *testing.T) {
	date := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	k1 := muhurta.DailyCacheKey(muhurta.DailyRequest{
		Location: domain.Location{Latitude: 27.7172001, Longitude: 85.3240001, Timezone: "Asia/Kathmandu"},
		Date:     date,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	k2 := muhurta.DailyCacheKey(muhurta.DailyRequest{
		Location: domain.Location{Latitude: 27.7172004, Longitude: 85.3240004, Timezone: "Asia/Kathmandu"},
		Date:     date,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if k1 != k2 {
		t.Fatalf("%q vs %q", k1, k2)
	}
}
