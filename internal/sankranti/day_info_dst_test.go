package sankranti_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// Clocks change on Mar 8 and Nov 1, 2026 in New York; the saura day must still step by one.
func TestSolarMonthDayStepsByOneAcrossDST(t *testing.T) {
	tz, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	loc := domain.Location{Latitude: 40.71, Longitude: -74.0, Timezone: "America/New_York"}
	for _, start := range []time.Time{
		time.Date(2026, 3, 1, 0, 0, 0, 0, tz),
		time.Date(2026, 10, 25, 0, 0, 0, 0, tz),
	} {
		fe := fake.New()
		fe.BaseJD = ephemeris.TimeToJulianDay(start)
		fe.SunLon0, fe.SunSpeed = 305, 1 // no ingress in the next 14 days
		svc := &sankranti.Service{Eph: fe}
		prev := 0
		for i := range 14 {
			d := start.AddDate(0, 0, i)
			at := func(h int) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), h, 0, 0, 0, tz) }
			info, err := svc.DayInfo(context.Background(), loc, ephemeris.AyanamsaLahiri, d, sankranti.DayWindows{
				Sunrise: at(6), Sunset: at(18), NextSunrise: at(30), PrevSunset: at(-6),
			})
			if err != nil {
				t.Fatal(err)
			}
			got := info.SolarMonth.Day
			if prev > 0 && got != prev+1 {
				t.Errorf("%s: day=%d after %d", d.Format("2006-01-02"), got, prev)
			}
			prev = got
		}
	}
}
