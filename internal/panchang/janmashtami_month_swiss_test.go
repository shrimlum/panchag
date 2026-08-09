//go:build cgo && swiss

package panchang_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/panchang"
)

// TestJanmashtamiLunarMonthSwiss: Delhi 2026-09-04 (Krishna Janmashtami).
// Drik amanta Chandramasa is Shravana; purnimanta label is Bhadrapada.
func TestJanmashtamiLunarMonthSwiss(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Skip(err)
	}
	defer eph.Close()
	svc := &panchang.Service{Eph: eph}
	res, err := svc.Daily(context.Background(), panchang.DailyRequest{
		Location: domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"},
		Date:     time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Tithi.Number != 23 || res.Tithi.Name != "Ashtami" || res.Tithi.Paksha != "Krishna" {
		t.Fatalf("tithi=%s %s (#%d)", res.Tithi.Paksha, res.Tithi.Name, res.Tithi.Number)
	}
	if res.Nakshatra.Name != "Rohini" {
		t.Fatalf("nak=%s", res.Nakshatra.Name)
	}
	if res.LunarMonth.Scheme != anga.SchemeAmanta {
		t.Fatalf("scheme=%s want %s", res.LunarMonth.Scheme, anga.SchemeAmanta)
	}
	if res.LunarMonth.Number != 5 || res.LunarMonth.Name != "Shravana" {
		t.Fatalf("lunar_month=%d %s (want 5 Shravana amanta / Drik)",
			res.LunarMonth.Number, res.LunarMonth.Name)
	}
	if res.LunarMonth.PurnimantaNumber != 6 || res.LunarMonth.PurnimantaName != "Bhadrapada" {
		t.Fatalf("purnimanta=%d %s (want 6 Bhadrapada)",
			res.LunarMonth.PurnimantaNumber, res.LunarMonth.PurnimantaName)
	}
	foundNishita := false
	for _, m := range res.Muhurtas {
		if m.Name == "Nishita" {
			foundNishita = true
			ist := time.FixedZone("IST", 5*3600+30*60)
			if m.Start.In(ist).Hour() != 23 || m.Start.In(ist).Minute() != 57 {
				t.Fatalf("nishita start %s", m.Start.In(ist))
			}
		}
	}
	if !foundNishita {
		t.Fatal("missing Nishita")
	}
	if res.Moonrise == nil {
		t.Fatal("missing moonrise")
	}
}
