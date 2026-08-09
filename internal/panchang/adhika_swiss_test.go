//go:build cgo && swiss

package panchang_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestAdhikaMaasaSwiss(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	svc := &panchang.Service{Eph: eph}
	// Known adhika window (SE Lahiri Delhi scan): 2020-09-21 → Ashwin adhika.
	date := time.Date(2020, 9, 21, 0, 0, 0, 0, time.UTC)
	res, err := svc.Daily(context.Background(), panchang.DailyRequest{
		Location: domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"},
		Date:     date,
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.LunarMonth.Adhika {
		t.Fatalf("expected adhika on %s, got %+v", date.Format("2006-01-02"), res.LunarMonth)
	}
	if res.LunarMonth.Number != 7 || res.LunarMonth.Name != "Ashwin" {
		t.Fatalf("adhika month %+v", res.LunarMonth)
	}
	if res.Tithi.EndsAt == nil || res.Nakshatra.EndsAt == nil {
		t.Fatal("expected anga ends_at")
	}
}
