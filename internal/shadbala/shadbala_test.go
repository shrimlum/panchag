package shadbala_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestCompute(t *testing.T) {
	eph := fake.New()
	ks := &kundali.Service{Eph: eph}
	svc := &shadbala.Service{Eph: eph, Charts: ks}
	res, err := svc.Compute(context.Background(), shadbala.Request{
		Location:  domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Planets) != 7 {
		t.Fatal(len(res.Planets))
	}
	for _, p := range res.Planets {
		if p.Components.Total <= 0 {
			t.Fatalf("%+v", p)
		}
	}
}

type stubCaster struct {
	chart *kundali.Chart
	err   error
}

func (s stubCaster) Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error) {
	return s.chart, s.err
}

func TestComputeUsesInjectedCaster(t *testing.T) {
	eph := fake.New()
	chart := &kundali.Chart{
		Lagna:     15,
		LagnaSign: "Aries",
		Planets: []kundali.PlanetInChart{
			{Name: "Sun", Longitude: 10, SignNumber: 1, House: 1, Speed: 1},
			{Name: "Moon", Longitude: 40, SignNumber: 2, House: 2, Speed: 13},
			{Name: "Mars", Longitude: 80, SignNumber: 3, House: 3, Speed: 0.5},
			{Name: "Mercury", Longitude: 100, SignNumber: 4, House: 4, Speed: 1},
			{Name: "Jupiter", Longitude: 200, SignNumber: 7, House: 7, Speed: 0.1},
			{Name: "Venus", Longitude: 250, SignNumber: 9, House: 9, Speed: 1},
			{Name: "Saturn", Longitude: 300, SignNumber: 11, House: 11, Speed: 0.05},
		},
	}
	svc := &shadbala.Service{Eph: eph, Charts: stubCaster{chart: chart}}
	res, err := svc.Compute(context.Background(), shadbala.Request{
		Location:  domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "UTC"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Planets) != 7 {
		t.Fatal(len(res.Planets))
	}
}

func TestComputeRequiresCaster(t *testing.T) {
	svc := &shadbala.Service{Eph: fake.New()}
	_, err := svc.Compute(context.Background(), shadbala.Request{
		Location:  domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "UTC"},
		BirthTime: time.Now().UTC(),
	})
	if err == nil {
		t.Fatal("expected nil chart caster error")
	}
}
