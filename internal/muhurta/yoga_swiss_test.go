//go:build cgo && swiss

package muhurta_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestChicagoAmritKalamSwiss(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer eph.Close()
	loc := domain.Location{Latitude: 41.8781, Longitude: -87.6298, Timezone: "America/Chicago"}
	svc := &muhurta.Service{Eph: eph}
	res, err := svc.Daily(context.Background(), muhurta.DailyRequest{
		Location: loc, Date: time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	tz, _ := time.LoadLocation("America/Chicago")
	t.Logf("yogas=%d flags=%d sunrise=%s", len(res.Yogas), len(res.DayFlags), res.Sunrise.In(tz).Format("15:04:05"))
	for _, y := range res.Yogas {
		t.Logf("  %s %s–%s", y.Name, y.Start.In(tz).Format("15:04:05"), y.End.In(tz).Format("15:04:05"))
	}
	var amrit *muhurta.YogaWindow
	for i := range res.Yogas {
		if res.Yogas[i].Name == "Amrit Kalam" {
			amrit = &res.Yogas[i]
			break
		}
	}
	if amrit == nil {
		t.Fatal("missing amrit kalam")
	}
	start := amrit.Start.In(tz).Format("15:04")
	end := amrit.End.In(tz).Format("15:04")
	t.Logf("amrit %s – %s", start, end)
	if start != "13:47" && start != "13:46" && start != "13:48" {
		t.Errorf("amrit start %s want ~13:47", start)
	}
}
