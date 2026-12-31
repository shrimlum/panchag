package eclipse_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestEnrichCulturalSutakAndViewing(t *testing.T) {
	first := time.Date(2024, 4, 8, 16, 0, 0, 0, time.UTC)
	fourth := time.Date(2024, 4, 8, 20, 0, 0, 0, time.UTC)
	peak := time.Date(2024, 4, 8, 18, 0, 0, 0, time.UTC)
	ev := eclipse.Eclipse{
		Kind: eclipse.KindSolar, PeakTime: peak,
		Local: &eclipse.LocalView{
			Visible:  true,
			Contacts: eclipse.ContactsDTO{First: &first, Fourth: &fourth, Max: peak},
		},
	}
	// nil location → traditional fixed-hour Sutak
	err := eclipse.EnrichCulturalForTest(context.Background(), fake.New(), &ev, ephemeris.EclipseContacts{}, ephemeris.AyanamsaLahiri, "America/Chicago", false)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Sutak == nil || !ev.Sutak.Applies {
		t.Fatalf("sutak=%+v", ev.Sutak)
	}
	if !ev.Sutak.Start.Equal(first.Add(-12 * time.Hour)) {
		t.Fatalf("sutak start %v", ev.Sutak.Start)
	}
	if ev.Sutak.Relaxed == nil || ev.Sutak.Relaxed.Label != "kids_old_sick" {
		t.Fatalf("relaxed=%+v", ev.Sutak.Relaxed)
	}
	if ev.Sutak.StartLocal == "" || ev.Sutak.EndLocal == "" {
		t.Fatalf("missing local clocks: %+v", ev.Sutak)
	}
	if ev.Viewing == nil || ev.Viewing.Allowed || ev.Viewing.Note == "" {
		t.Fatalf("viewing=%+v", ev.Viewing)
	}
	if ev.MoonSign == nil || ev.MoonSign.Number < 1 || ev.MoonSign.Number > 12 {
		t.Fatalf("moon_sign=%+v", ev.MoonSign)
	}
	if ev.RashiImpacts == nil || len(ev.RashiImpacts.Signs) != 12 {
		t.Fatalf("rashi_impacts=%+v", ev.RashiImpacts)
	}
}

func TestEnrichCulturalLunarUmbralWindow(t *testing.T) {
	first := time.Date(2025, 3, 14, 5, 11, 0, 0, time.UTC)
	fourth := time.Date(2025, 3, 14, 8, 47, 0, 0, time.UTC)
	totBeg := time.Date(2025, 3, 14, 6, 27, 0, 0, time.UTC)
	totEnd := time.Date(2025, 3, 14, 7, 31, 0, 0, time.UTC)
	peak := time.Date(2025, 3, 14, 6, 59, 0, 0, time.UTC)
	ev := eclipse.Eclipse{
		Kind: eclipse.KindLunar, PeakTime: peak,
		Local: &eclipse.LocalView{
			Visible: true,
			Contacts: eclipse.ContactsDTO{
				First: &first, Second: &totBeg, Third: &totEnd, Fourth: &fourth, Max: peak,
			},
		},
	}
	err := eclipse.EnrichCulturalForTest(context.Background(), fake.New(), &ev, ephemeris.EclipseContacts{}, ephemeris.AyanamsaLahiri, "America/Chicago", true)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Sutak == nil || !ev.Sutak.Applies {
		t.Fatalf("sutak=%+v", ev.Sutak)
	}
	wantStart := first.Add(-9 * time.Hour)
	if !ev.Sutak.Start.Equal(wantStart) || !ev.Sutak.End.Equal(fourth) {
		t.Fatalf("sutak start=%v end=%v want start=%v end=%v", ev.Sutak.Start, ev.Sutak.End, wantStart, fourth)
	}
	if ev.Viewing == nil || !ev.Viewing.Allowed {
		t.Fatalf("viewing=%+v", ev.Viewing)
	}
	if ev.RashiImpacts == nil || len(ev.RashiImpacts.Signs) != 12 {
		t.Fatalf("rashi_impacts=%+v", ev.RashiImpacts)
	}
}

func TestEnrichCulturalUsesGlobalWhenNotVisible(t *testing.T) {
	gFirst := time.Date(2024, 3, 25, 6, 0, 0, 0, time.UTC)
	gFourth := time.Date(2024, 3, 25, 9, 0, 0, 0, time.UTC)
	ev := eclipse.Eclipse{
		Kind: eclipse.KindLunar, PeakTime: gFirst.Add(time.Hour),
		Local: &eclipse.LocalView{Visible: false},
	}
	global := ephemeris.EclipseContacts{First: &gFirst, Fourth: &gFourth}
	err := eclipse.EnrichCulturalForTest(context.Background(), fake.New(), &ev, global, ephemeris.AyanamsaLahiri, "Asia/Kolkata", true)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Sutak == nil || ev.Sutak.Applies {
		t.Fatalf("sutak=%+v", ev.Sutak)
	}
	if !ev.Sutak.End.Equal(gFourth) {
		t.Fatalf("end=%v", ev.Sutak.End)
	}
	if ev.Viewing == nil || !ev.Viewing.Allowed {
		t.Fatalf("viewing=%+v", ev.Viewing)
	}
	if ev.RashiImpacts == nil || len(ev.RashiImpacts.Signs) != 12 {
		t.Fatalf("rashi_impacts=%+v", ev.RashiImpacts)
	}
}

func TestFindGeometryAttachesMoonSignAndViewing(t *testing.T) {
	svc := &eclipse.Service{Eph: fake.New()}
	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From: from, To: from.AddDate(0, 0, 60), Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) == 0 {
		t.Skip("no geometry eclipses in window")
	}
	for _, e := range evs {
		if e.Viewing == nil {
			t.Fatalf("missing viewing: %+v", e)
		}
		if e.MoonSign == nil {
			t.Fatalf("missing moon_sign: %+v", e)
		}
		if e.RashiImpacts == nil || len(e.RashiImpacts.Signs) != 12 {
			t.Fatalf("missing rashi_impacts: %+v", e)
		}
		if e.Sutak != nil {
			t.Fatalf("geometry should omit sutak without contacts: %+v", e.Sutak)
		}
	}
}
