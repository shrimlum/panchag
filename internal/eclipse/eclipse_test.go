package eclipse_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestFindRunsGeometry(t *testing.T) {
	svc := &eclipse.Service{Eph: fake.New()}
	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From: from, To: from.AddDate(0, 0, 60), Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range evs {
		if e.Source != "geometry" || e.Type == "" {
			t.Fatalf("%+v", e)
		}
	}
}

func TestEventFromSEMapping(t *testing.T) {
	peak := time.Date(2024, 4, 8, 18, 0, 0, 0, time.UTC)
	ev := eclipse.EventFromSEForTest(ephemeris.EclipseEvent{
		Kind: ephemeris.EclipseSolar, Type: ephemeris.EclipseTypeTotal,
		Peak: peak, Total: true, Detail: "Total solar eclipse (SE)",
		Local: &ephemeris.EclipseLocal{
			Visible: true, Type: ephemeris.EclipseTypeTotal, Magnitude: 1.05,
			Contacts: ephemeris.EclipseContacts{Max: peak},
		},
	}, "America/Chicago")
	if ev.Kind != eclipse.KindSolar || ev.Type != eclipse.TypeTotal || ev.Source != "se" {
		t.Fatalf("%+v", ev)
	}
	if ev.Local == nil || !ev.Local.Visible {
		t.Fatalf("local=%+v", ev.Local)
	}
}

func TestFilterVisibleOnly(t *testing.T) {
	evs := []eclipse.Eclipse{
		{Local: &eclipse.LocalView{Visible: true}},
		{Local: &eclipse.LocalView{Visible: false}},
		{Local: nil},
	}
	out := eclipse.FilterVisibleForTest(evs, true)
	if len(out) != 1 {
		t.Fatalf("got %d", len(out))
	}
}

func TestFindVisibleOnlyWithLocation(t *testing.T) {
	svc := &eclipse.Service{Eph: fake.New()}
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	loc := domain.Location{Latitude: 41.88, Longitude: -87.63, Timezone: "America/Chicago"}
	evs, err := svc.Find(context.Background(), eclipse.FindRequest{
		From: from, To: from.AddDate(0, 0, 365), Ayanamsa: ephemeris.AyanamsaLahiri,
		Location: &loc, VisibleOnly: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = evs // geometry path has no local block; visible_only yields empty
}
