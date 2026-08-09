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

// One-week New Delhi calendar pinned from Drik Panchang (geoname 1261481), Aug 5–11 2026.
// Sunrise times are minute-resolution; allow ±90s. Angas are udaya (at sunrise).
var drikWeek = []struct {
	date, weekday, sunrise, sunset string
	tithiNum                       int
	tithi, nak, yoga, karana       string
}{
	{"2026-08-05", "Wednesday", "05:45", "19:09", 22, "Krishna Saptami", "Ashwini", "Shula", "Vishti"},
	{"2026-08-06", "Thursday", "05:45", "19:08", 23, "Krishna Ashtami", "Bharani", "Ganda", "Balava"},
	{"2026-08-07", "Friday", "05:46", "19:08", 24, "Krishna Navami", "Krittika", "Vriddhi", "Taitila"},
	{"2026-08-08", "Saturday", "05:46", "19:07", 25, "Krishna Dashami", "Rohini", "Dhruva", "Vishti"},
	{"2026-08-09", "Sunday", "05:47", "19:06", 26, "Krishna Ekadashi", "Mrigashira", "Harshana", "Balava"},
	{"2026-08-10", "Monday", "05:47", "19:05", 27, "Krishna Dwadashi", "Ardra", "Vajra", "Taitila"},
	// Trayodashi is kshaya (skipped at sunrise); Drik day header shows Chaturdashi (14).
	{"2026-08-11", "Tuesday", "05:48", "19:04", 29, "Krishna Chaturdashi", "Punarvasu", "Siddhi", "Vishti"},
}

func TestWeekCalendarAgainstDrik(t *testing.T) {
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
	loc := mustLoc(t, "Asia/Kolkata")

	t.Logf("%-12s %-10s %-5s %-5s %-22s %-12s %-10s %-8s",
		"Date", "Weekday", "Rise", "Set", "Tithi", "Nakshatra", "Yoga", "Karana")
	for _, want := range drikWeek {
		date, _ := time.Parse("2006-01-02", want.date)
		res, err := svc.Daily(context.Background(), panchang.DailyRequest{
			Location: domain.Location{
				Latitude: 28.6139, Longitude: 77.2090, Altitude: 216, Timezone: "Asia/Kolkata",
			},
			Date: date, Ayanamsa: ephemeris.AyanamsaLahiri,
		})
		if err != nil {
			t.Fatalf("%s: %v", want.date, err)
		}
		gotTithi := res.Tithi.Paksha + " " + res.Tithi.Name
		t.Logf("%-12s %-10s %-5s %-5s %-22s %-12s %-10s %-8s",
			res.Date, res.Vara.English,
			res.Sunrise.In(loc).Format("15:04"), res.Sunset.In(loc).Format("15:04"),
			gotTithi, res.Nakshatra.Name, res.Yoga.Name, res.Karana.Name)

		if res.Vara.English != want.weekday {
			t.Errorf("%s weekday got %s want %s", want.date, res.Vara.English, want.weekday)
		}
		if res.Tithi.Number != want.tithiNum || gotTithi != want.tithi {
			t.Errorf("%s tithi got %s (#%d) want %s (#%d)", want.date, gotTithi, res.Tithi.Number, want.tithi, want.tithiNum)
		}
		if res.Nakshatra.Name != want.nak {
			t.Errorf("%s nakshatra got %s want %s", want.date, res.Nakshatra.Name, want.nak)
		}
		if res.Yoga.Name != want.yoga {
			t.Errorf("%s yoga got %s want %s", want.date, res.Yoga.Name, want.yoga)
		}
		if res.Karana.Name != want.karana {
			t.Errorf("%s karana got %s want %s", want.date, res.Karana.Name, want.karana)
		}
		if d := localClockDiff(t, res.Sunrise, "Asia/Kolkata", want.sunrise+":00"); d > 45*time.Second {
			t.Errorf("%s sunrise delta %v (got %s want %s)", want.date, d, res.Sunrise.In(loc).Format("15:04:05"), want.sunrise)
		}
		if d := localClockDiff(t, res.Sunset, "Asia/Kolkata", want.sunset+":00"); d > 45*time.Second {
			t.Errorf("%s sunset delta %v (got %s want %s)", want.date, d, res.Sunset.In(loc).Format("15:04:05"), want.sunset)
		}
	}
}
