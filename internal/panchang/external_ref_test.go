//go:build cgo && swiss

package panchang_test

import (
	"context"
	"math"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/panchang"
)

// External references for New Delhi, 2026-08-05 (Lahiri):
//
// Drik Panchang (https://www.drikpanchang.com/panchang/day-panchang.html?date=05/08/2026&geoname-id=1261481):
//   Sunrise 05:45 AM, Sunset 07:09 PM IST
//   Krishna Saptami, Ashwini, Shula, Budhawara; Chandramasa Shravana
//   Lahiri ayanamsa printed ~24.235295°
//
// Astrodienst Swiss Ephemeris (local swetest / www.astro.com/swisseph):
//   At 2026-08-05 00:14:38 UT ≈ sunrise, -sid1 (Lahiri):
//   Sun 108°23'42.5, Moon 4°26'05.8, ayanamsa 24°13'51.97

func TestAgainstDrikAndSwissEphemeris(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer eph.Close()

	svc := &panchang.Service{Eph: eph}
	date, _ := time.Parse("2006-01-02", "2026-08-05")
	res, err := svc.Daily(context.Background(), panchang.DailyRequest{
		Location: domain.Location{
			Latitude: 28.6139, Longitude: 77.2090, Altitude: 216, Timezone: "Asia/Kolkata",
		},
		Date: date, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	loc := mustLoc(t, "Asia/Kolkata")

	t.Run("drik_panchang_angas", func(t *testing.T) {
		if res.Tithi.Number != 22 || res.Tithi.Name != "Saptami" || res.Tithi.Paksha != "Krishna" {
			t.Errorf("tithi got %s %s (#%d); Drik: Krishna Saptami", res.Tithi.Paksha, res.Tithi.Name, res.Tithi.Number)
		}
		if res.Nakshatra.Number != 1 || res.Nakshatra.Name != "Ashwini" {
			t.Errorf("nakshatra got %s (#%d); Drik: Ashwini", res.Nakshatra.Name, res.Nakshatra.Number)
		}
		if res.Yoga.Name != "Shula" {
			t.Errorf("yoga got %s; Drik: Shula", res.Yoga.Name)
		}
		if res.Vara.English != "Wednesday" {
			t.Errorf("vara got %s; Drik: Wednesday/Budhawara", res.Vara.English)
		}
		if res.LunarMonth.Name != "Ashadha" {
			t.Errorf("lunar month (amanta) got %s; want Ashadha (Drik day page Chandramasa Shravana is purnimanta)", res.LunarMonth.Name)
		}
		if res.LunarMonth.PurnimantaName != "Shravana" {
			t.Errorf("purnimanta got %s; Drik Chandramasa display: Shravana", res.LunarMonth.PurnimantaName)
		}
		if res.Karana.Name != "Vishti" {
			// Drik: Vishti until 09:26 AM — sunrise is before that, so Vishti is correct.
			t.Errorf("karana at sunrise got %s; Drik: Vishti at sunrise", res.Karana.Name)
		}
	})

	t.Run("drik_sunrise_sunset", func(t *testing.T) {
		// Drik prints minute resolution (05:45 / 07:09). Allow ±90s.
		if d := localClockDiff(t, res.Sunrise, "Asia/Kolkata", "05:45:00"); d > 45*time.Second {
			t.Errorf("sunrise %s vs Drik 05:45 (delta %v)", res.Sunrise.In(loc).Format("15:04:05"), d)
		}
		if d := localClockDiff(t, res.Sunset, "Asia/Kolkata", "19:09:00"); d > 45*time.Second {
			t.Errorf("sunset %s vs Drik 07:09 (delta %v)", res.Sunset.In(loc).Format("15:04:05"), d)
		}
	})

	t.Run("astro_com_swisseph_positions", func(t *testing.T) {
		// Hard-pinned from Astrodienst swetest -sid1 at sunrise UT (upper limb + refraction).
		const (
			wantSun  = 108.3952530
			wantMoon = 4.4366806
			wantAya  = 24.2285662
			tolDeg   = 0.001 // ~3.6"
		)
		sun := planetLon(res, "Sun")
		moon := planetLon(res, "Moon")
		if math.Abs(sun-wantSun) > tolDeg {
			t.Errorf("Sun lon %.6f want %.6f (swetest)", sun, wantSun)
		}
		if math.Abs(moon-wantMoon) > tolDeg {
			t.Errorf("Moon lon %.6f want %.6f (swetest)", moon, wantMoon)
		}
		jd := ephemeris.TimeToJulianDay(res.Sunrise)
		aya, err := eph.AyanamsaDegrees(context.Background(), jd, ephemeris.AyanamsaLahiri)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(aya-wantAya) > 0.01 {
			t.Errorf("ayanamsa %.6f want ~%.6f (swetest); Drik prints 24.235295", aya, wantAya)
		}
	})
}

func planetLon(res *panchang.DailyResult, name string) float64 {
	for _, p := range res.Planets {
		if p.Name == name {
			return p.Longitude
		}
	}
	return -1
}
