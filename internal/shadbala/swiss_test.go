//go:build cgo && swiss

package shadbala_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestShadbalaBPSSwissShape(t *testing.T) {
	eph, err := swe.Open("")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	svc := &shadbala.Service{Eph: eph, Charts: &kundali.Service{Eph: eph}}
	res, err := svc.Compute(context.Background(), shadbala.Request{
		Location:  domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Planets) != 7 || len(res.Bhavas) != 12 {
		t.Fatalf("planets=%d bhavas=%d", len(res.Planets), len(res.Bhavas))
	}
	for _, p := range res.Planets {
		if p.Components.SthanaParts.Uccha < 0 || p.Components.SthanaParts.Uccha > 60.01 {
			t.Fatalf("%s uccha %+v", p.Planet, p.Components.SthanaParts)
		}
		if p.Components.Naisargika <= 0 {
			t.Fatalf("%s naisargika", p.Planet)
		}
		if p.RequiredVirupa != p.RequiredRupa*60 {
			t.Fatalf("%s required mismatch", p.Planet)
		}
	}
	if res.Bhavas[0].House != 1 || res.Bhavas[11].House != 12 {
		t.Fatalf("bhava houses %+v", res.Bhavas[0])
	}
}
