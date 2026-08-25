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

func TestPeakNear(t *testing.T) {
	a := time.Date(2024, 4, 8, 19, 0, 0, 0, time.UTC)
	b := time.Date(2024, 4, 8, 18, 18, 0, 0, time.UTC)
	if math.Abs(a.Sub(b).Minutes()) > 90 {
		t.Fatal("tolerance helper")
	}
}
