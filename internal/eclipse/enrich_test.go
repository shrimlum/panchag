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
	global := ephemeris.EclipseContacts{}
	err := eclipse.EnrichCulturalForTest(context.Background(), fake.New(), &ev, global, ephemeris.AyanamsaLahiri, "America/Chicago", true)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Sutak == nil || !ev.Sutak.Applies {
		t.Fatalf("sutak=%+v", ev.Sutak)
	}
	if !ev.Sutak.Start.Equal(first.Add(-12 * time.Hour)) {
		t.Fatalf("sutak start %v", ev.Sutak.Start)
	}
	if ev.Sutak.StartLocal == "" || ev.Sutak.EndLocal == "" {
		t.Fatalf("missing local clocks: %+v", ev.Sutak)
	}
	if ev.Viewing == nil || ev.Viewing.Allowed || ev.Viewing.Favourable {
		t.Fatalf("viewing=%+v", ev.Viewing)
	}
	if ev.MoonSign == nil || ev.MoonSign.Number < 1 || ev.MoonSign.Number > 12 {
		t.Fatalf("moon_sign=%+v", ev.MoonSign)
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
	err := eclipse.EnrichCulturalForTest(context.Background(), fake.New(), &ev, global, ephemeris.AyanamsaLahiri, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Sutak == nil || ev.Sutak.Applies {
		t.Fatalf("sutak=%+v", ev.Sutak)
	}
	if !ev.Sutak.Start.Equal(gFirst.Add(-9 * time.Hour)) {
		t.Fatalf("start=%v", ev.Sutak.Start)
	}
	if ev.Viewing == nil || !ev.Viewing.Allowed || ev.Viewing.Favourable {
		t.Fatalf("viewing=%+v", ev.Viewing)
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
		if e.Sutak != nil {
			t.Fatalf("geometry should omit sutak without contacts: %+v", e.Sutak)
		}
	}
}
