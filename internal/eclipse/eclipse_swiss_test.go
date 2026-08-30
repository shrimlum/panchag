//go:build cgo && swiss

package eclipse_test

import (
	"context"
	"math"
	"os"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
)

func openSwiss(t *testing.T) ephemeris.Ephemeris {
	t.Helper()
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	return eph
}

func TestFindSwissGlobal2024(t *testing.T) {
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) < 4 {
		t.Fatalf("expected >=4 2024 eclipses, got %d", len(evs))
	}
	hasSutak := false
	for _, e := range evs {
		if e.Source != "se" {
			t.Fatalf("want source=se, got %q", e.Source)
		}
		if e.Type == "" || e.Type == eclipse.TypeNone {
			t.Fatalf("missing type: %+v", e)
		}
		if e.MoonSign == nil {
			t.Fatalf("missing moon_sign: %+v", e)
		}
		if e.Viewing == nil {
			t.Fatalf("missing viewing: %+v", e)
		}
		if e.Sutak != nil {
			hasSutak = true
		}
	}
	if !hasSutak {
		t.Fatal("expected at least one eclipse with global Sutak contacts")
	}
}

func TestFindSwissSolarChicago2024(t *testing.T) {
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	loc := domain.Location{Latitude: 41.8781, Longitude: -87.6298, Timezone: "America/Chicago"}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2024, 4, 30, 0, 0, 0, 0, time.UTC),
		Location: &loc,
	})
	if err != nil {
		t.Fatal(err)
	}
	var solar *eclipse.Eclipse
	for i := range evs {
		if evs[i].Kind == eclipse.KindSolar {
			solar = &evs[i]
			break
		}
	}
	if solar == nil {
		t.Fatal("no solar eclipse in April 2024")
	}
	if solar.Local == nil || !solar.Local.Visible {
		t.Fatalf("Chicago should see 2024-04-08 eclipse: %+v", solar)
	}
	want := time.Date(2024, 4, 8, 18, 18, 0, 0, time.UTC)
	if d := solar.PeakTime.Sub(want).Abs(); d > 90*time.Minute {
		t.Fatalf("peak=%v want ~%v", solar.PeakTime, want)
	}
	if solar.Sutak == nil || !solar.Sutak.Applies {
		t.Fatalf("sutak=%+v", solar.Sutak)
	}
	if solar.MoonSign == nil || solar.MoonSign.Number < 1 {
		t.Fatalf("moon_sign=%+v", solar.MoonSign)
	}
	if solar.Viewing == nil || solar.Viewing.Allowed {
		t.Fatalf("viewing=%+v", solar.Viewing)
	}
}

func TestFindSwissLunarVisibleChicago2024(t *testing.T) {
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	loc := domain.Location{Latitude: 41.8781, Longitude: -87.6298, Timezone: "America/Chicago"}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Location: &loc,
	})
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for i := range evs {
		if evs[i].Kind != eclipse.KindLunar || evs[i].Local == nil {
			continue
		}
		if evs[i].Local.Visible {
			found = true
			if evs[i].Local.Type == eclipse.TypeNone {
				t.Fatalf("visible but type none: %+v", evs[i])
			}
			break
		}
	}
	if !found {
		t.Fatal("expected at least one locally visible lunar eclipse from Chicago in 2024")
	}
}

func TestFindSwissVisibleOnly(t *testing.T) {
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	loc := domain.Location{Latitude: 41.8781, Longitude: -87.6298, Timezone: "America/Chicago"}
	all, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Location: &loc,
	})
	if err != nil {
		t.Fatal(err)
	}
	vis, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Location: &loc, VisibleOnly: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(vis) > len(all) {
		t.Fatalf("visible=%d all=%d", len(vis), len(all))
	}
	for _, e := range vis {
		if e.Local == nil || !e.Local.Visible {
			t.Fatalf("%+v", e)
		}
	}
	// Chicago 2024 should see at least the April solar eclipse
	if len(vis) < 1 {
		t.Fatalf("expected visible eclipses from Chicago")
	}
}

func TestFindSwissLunarChicagoSutakMatchesContacts(t *testing.T) {
	// Chicago IL 14 Mar 2025: umbral ~12:11 AM–3:47 AM; traditional Sutak = 9h before first.
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	loc := domain.Location{Latitude: 41.8781, Longitude: -87.6298, Timezone: "America/Chicago"}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2025, 3, 10, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2025, 3, 20, 0, 0, 0, 0, time.UTC),
		Location: &loc, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	var lunar *eclipse.Eclipse
	for i := range evs {
		if evs[i].Kind == eclipse.KindLunar {
			lunar = &evs[i]
			break
		}
	}
	if lunar == nil || lunar.Local == nil || !lunar.Local.Visible {
		t.Fatalf("expected visible lunar in Chicago: %+v", lunar)
	}
	c := lunar.Local.Contacts
	if c.First == nil || c.Fourth == nil {
		t.Fatalf("umbral contacts missing: %+v", c)
	}
	chi, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	wantFirst := time.Date(2025, 3, 14, 0, 11, 0, 0, chi)
	wantFourth := time.Date(2025, 3, 14, 3, 47, 0, 0, chi)
	if d := c.First.Sub(wantFirst).Abs(); d > 2*time.Minute {
		t.Fatalf("first=%v want ~%v", c.First.In(chi), wantFirst)
	}
	if d := c.Fourth.Sub(wantFourth).Abs(); d > 2*time.Minute {
		t.Fatalf("fourth=%v want ~%v", c.Fourth.In(chi), wantFourth)
	}
	if lunar.Sutak == nil || !lunar.Sutak.Applies || lunar.Sutak.Scheme != eclipse.SchemeTraditional {
		t.Fatalf("sutak=%+v", lunar.Sutak)
	}
	if d := lunar.Sutak.End.Sub(wantFourth).Abs(); d > 2*time.Minute {
		t.Fatalf("sutak end=%v want ~%v", lunar.Sutak.End.In(chi), wantFourth)
	}
	wantStart := c.First.Add(-9 * time.Hour)
	if d := lunar.Sutak.Start.Sub(wantStart).Abs(); d > time.Second {
		t.Fatalf("sutak start=%v want %v", lunar.Sutak.Start.In(chi), wantStart.In(chi))
	}
	if lunar.Sutak.Relaxed == nil || !lunar.Sutak.Relaxed.Start.Equal(c.First.Add(-3*time.Hour)) {
		t.Fatalf("relaxed=%+v", lunar.Sutak.Relaxed)
	}
}

func TestFindSwissLunarAshburnSutakTraditional(t *testing.T) {
	// Ashburn VA 28 Aug 2026: umbral ~10:34 PM–1:51 AM; traditional 9h / 3h leads.
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	loc := domain.Location{Latitude: 39.0438, Longitude: -77.4874, Timezone: "America/New_York"}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC),
		Location: &loc, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	var lunar *eclipse.Eclipse
	for i := range evs {
		if evs[i].Kind == eclipse.KindLunar {
			lunar = &evs[i]
			break
		}
	}
	if lunar == nil || lunar.Local == nil || !lunar.Local.Visible || lunar.Sutak == nil {
		t.Fatalf("expected visible lunar with sutak: %+v", lunar)
	}
	c := lunar.Local.Contacts
	if c.First == nil || c.Fourth == nil {
		t.Fatalf("umbral contacts missing: %+v", c)
	}
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	wantEnd := time.Date(2026, 8, 28, 1, 51, 0, 0, ny)
	if d := lunar.Sutak.End.Sub(wantEnd).Abs(); d > 2*time.Minute {
		t.Fatalf("sutak end %v want ~%v", lunar.Sutak.End.In(ny), wantEnd)
	}
	wantMain := c.First.Add(-9 * time.Hour)
	wantKids := c.First.Add(-3 * time.Hour)
	if d := lunar.Sutak.Start.Sub(wantMain).Abs(); d > time.Second {
		t.Fatalf("sutak start %v want %v", lunar.Sutak.Start.In(ny), wantMain.In(ny))
	}
	if lunar.Sutak.Relaxed == nil {
		t.Fatal("missing relaxed sutak")
	}
	if d := lunar.Sutak.Relaxed.Start.Sub(wantKids).Abs(); d > time.Second {
		t.Fatalf("relaxed start %v want %v", lunar.Sutak.Relaxed.Start.In(ny), wantKids.In(ny))
	}
	if lunar.Local.Contacts.PenumbralFirst == nil || lunar.Local.Contacts.PenumbralFourth == nil {
		t.Fatalf("expected penumbral contacts on lunar eclipse")
	}
}

func TestFindSwissSolarFairfieldSutakTraditionalAug2026(t *testing.T) {
	// Fairfield CT 12 Aug 2026: traditional solar Sutak = 12h / 3h before first contact.
	eph := openSwiss(t)
	svc := &eclipse.Service{Eph: eph}
	loc := domain.Location{Latitude: 41.1412, Longitude: -73.2637, Timezone: "America/New_York"}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From:     time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC),
		Location: &loc, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	var solar *eclipse.Eclipse
	for i := range evs {
		if evs[i].Kind == eclipse.KindSolar {
			solar = &evs[i]
			break
		}
	}
	if solar == nil || solar.Local == nil || !solar.Local.Visible || solar.Sutak == nil || solar.Sutak.Relaxed == nil {
		t.Fatalf("expected visible solar with sutak: %+v", solar)
	}
	c := solar.Local.Contacts
	if c.First == nil || c.Fourth == nil {
		t.Fatalf("contacts missing: %+v", c)
	}
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	wantEnd := time.Date(2026, 8, 12, 14, 40, 0, 0, ny)
	if d := solar.Sutak.End.Sub(wantEnd).Abs(); d > 3*time.Minute {
		t.Fatalf("sutak end %v want ~%v", solar.Sutak.End.In(ny), wantEnd)
	}
	wantMain := c.First.Add(-12 * time.Hour)
	wantKids := c.First.Add(-3 * time.Hour)
	if d := solar.Sutak.Start.Sub(wantMain).Abs(); d > time.Second {
		t.Fatalf("sutak start %v want %v", solar.Sutak.Start.In(ny), wantMain.In(ny))
	}
	if d := solar.Sutak.Relaxed.Start.Sub(wantKids).Abs(); d > time.Second {
		t.Fatalf("relaxed start %v want %v", solar.Sutak.Relaxed.Start.In(ny), wantKids.In(ny))
	}
}

func TestPeakNear(t *testing.T) {
	a := time.Date(2024, 4, 8, 19, 0, 0, 0, time.UTC)
	b := time.Date(2024, 4, 8, 18, 18, 0, 0, time.UTC)
	if math.Abs(a.Sub(b).Minutes()) > 90 {
		t.Fatal("tolerance helper")
	}
}
