//go:build cgo && swiss

package eclipse_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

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
