//go:build cgo && swiss

package panchang_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
)

func (c drikCase) checkSun(t *testing.T, res *panchang.DailyResult) {
	t.Helper()
	want, tol := c.f.Expect, c.f.Tolerances
	c.checkClock(t, "sunrise", res.Sunrise, want.SunriseLocal, tolerance(tol.SunriseSeconds, 120*time.Second))
	c.checkClock(t, "sunset", res.Sunset, want.SunsetLocal, tolerance(tol.SunsetSeconds, 120*time.Second))
}

func (c drikCase) checkMoon(t *testing.T, res *panchang.DailyResult) {
	t.Helper()
	want, tol := c.f.Expect, c.f.Tolerances
	c.checkClockPtr(t, "moonrise", res.Moonrise, want.MoonriseLocal, tolerance(tol.MoonriseSeconds, 300*time.Second))
	c.checkClockPtr(t, "moonset", res.Moonset, want.MoonsetLocal, tolerance(tol.MoonsetSeconds, 300*time.Second))
}

func (c drikCase) checkAngas(t *testing.T, res *panchang.DailyResult) {
	t.Helper()
	want, slack := c.f.Expect, c.f.Tolerances.AngaNumberSlack
	if want.TithiNumber > 0 && absInt(res.Tithi.Number-want.TithiNumber) > slack {
		t.Errorf("tithi got %d want %d", res.Tithi.Number, want.TithiNumber)
	}
	if want.NakshatraNumber > 0 && absInt(res.Nakshatra.Number-want.NakshatraNumber) > slack {
		t.Errorf("nakshatra got %d want %d", res.Nakshatra.Number, want.NakshatraNumber)
	}
	if want.YogaNumber > 0 && absInt(res.Yoga.Number-want.YogaNumber) > slack {
		t.Errorf("yoga got %d want %d", res.Yoga.Number, want.YogaNumber)
	}
	if want.VaraEnglish != "" && res.Vara.English != want.VaraEnglish {
		t.Errorf("vara got %q want %q", res.Vara.English, want.VaraEnglish)
	}
	if want.KaranaName != "" && res.Karana.Name != want.KaranaName {
		t.Errorf("karana got %q want %q", res.Karana.Name, want.KaranaName)
	}
}

func (c drikCase) checkAngaEnds(t *testing.T, res *panchang.DailyResult) {
	t.Helper()
	want := c.f.Expect
	tol := tolerance(c.f.Tolerances.AngaEndSeconds, 120*time.Second)
	c.checkClockPtr(t, "tithi ends_at", res.Tithi.EndsAt, want.TithiEndsLocal, tol)
	c.checkClockPtr(t, "nakshatra ends_at", res.Nakshatra.EndsAt, want.NakshatraEndsLocal, tol)
	c.checkClockPtr(t, "yoga ends_at", res.Yoga.EndsAt, want.YogaEndsLocal, tol)
}

func (c drikCase) checkMonths(t *testing.T, res *panchang.DailyResult) {
	t.Helper()
	want := c.f.Expect
	lunar, solar := res.LunarMonth, res.SolarMonth
	if want.LunarMonthNumber > 0 && lunar.Number != want.LunarMonthNumber {
		t.Errorf("lunar_month got %d want %d", lunar.Number, want.LunarMonthNumber)
	}
	if want.LunarMonthName != "" && lunar.Name != want.LunarMonthName {
		t.Errorf("lunar_month name got %q want %q", lunar.Name, want.LunarMonthName)
	}
	if want.PurnimantaNumber > 0 && lunar.PurnimantaNumber != want.PurnimantaNumber {
		t.Errorf("purnimanta got %d want %d", lunar.PurnimantaNumber, want.PurnimantaNumber)
	}
	if want.PurnimantaName != "" && lunar.PurnimantaName != want.PurnimantaName {
		t.Errorf("purnimanta name got %q want %q", lunar.PurnimantaName, want.PurnimantaName)
	}
	if want.Adhika != nil && lunar.Adhika != *want.Adhika {
		t.Errorf("adhika got %v want %v", lunar.Adhika, *want.Adhika)
	}
	if want.SolarMonthNumber > 0 && solar.Number != want.SolarMonthNumber {
		t.Errorf("solar_month got %d want %d", solar.Number, want.SolarMonthNumber)
	}
	if want.SolarMonthDay > 0 && solar.Day != want.SolarMonthDay {
		t.Errorf("solar_month.day got %d want %d", solar.Day, want.SolarMonthDay)
	}
	if want.IsSankrantiDay != nil && solar.IsSankrantiDay != *want.IsSankrantiDay {
		t.Errorf("is_sankranti_day got %v want %v", solar.IsSankrantiDay, *want.IsSankrantiDay)
	}
}

func (c drikCase) checkFestivals(t *testing.T, svc *festival.Service) {
	t.Helper()
	if len(c.f.Expect.Festivals) == 0 {
		return
	}
	res, err := svc.Day(context.Background(), festival.DayRequest{
		Location: c.loc, Date: c.date, Ayanamsa: c.aya,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, m := range res.Festivals {
		got[m.ID] = true
	}
	for _, id := range c.f.Expect.Festivals {
		if !got[id] {
			t.Errorf("missing festival %q in %+v", id, res.Festivals)
		}
	}
}
