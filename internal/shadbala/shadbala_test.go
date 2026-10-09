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
	"github.com/shrimlum/panchang/internal/varga"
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
	if len(res.Bhavas) != 12 {
		t.Fatalf("bhavas %d", len(res.Bhavas))
	}
	for _, p := range res.Planets {
		if p.Components.Total <= 0 {
			t.Fatalf("%+v", p)
		}
		if p.Components.SthanaParts.Total <= 0 && p.Components.Naisargika <= 0 {
			t.Fatalf("empty parts %+v", p.Components)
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
		Vargas: map[string][]varga.Placement{
			"D9": {
				{Body: "Sun", SignNumber: 1}, {Body: "Moon", SignNumber: 2},
				{Body: "Mars", SignNumber: 3}, {Body: "Mercury", SignNumber: 4},
				{Body: "Jupiter", SignNumber: 7}, {Body: "Venus", SignNumber: 9},
				{Body: "Saturn", SignNumber: 11},
			},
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
	if len(res.Planets) != 7 || len(res.Bhavas) != 12 {
		t.Fatalf("planets=%d bhavas=%d", len(res.Planets), len(res.Bhavas))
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

func TestUcchaMaxAtExaltation(t *testing.T) {
	// Sun deep exalt 10° Aries → max uccha ≈ 60
	v := shadbala.UcchaVirupa(ephemeris.Sun, 10)
	if v < 59 || v > 60 {
		t.Fatalf("uccha at exalt got %v", v)
	}
	// At deep debil 190 → 0
	v0 := shadbala.UcchaVirupa(ephemeris.Sun, 190)
	if v0 > 1 {
		t.Fatalf("uccha at debil got %v", v0)
	}
}

func TestDigPeakNearSixty(t *testing.T) {
	// BPHS: Saturn peaks at Desc (Asc+180); Merc/Jup at Asc; Sun/Mars at MC; Moon/Venus at IC.
	asc, mc := 0.0, 90.0
	desc := 180.0
	ic := 270.0
	if d := shadbala.DigVirupa(ephemeris.Saturn, desc, asc, mc); d < 59 {
		t.Fatalf("saturn dig at Desc got %v", d)
	}
	if d := shadbala.DigVirupa(ephemeris.Saturn, asc, asc, mc); d > 1 {
		t.Fatalf("saturn dig at Asc (weak) got %v", d)
	}
	if d := shadbala.DigVirupa(ephemeris.Jupiter, asc, asc, mc); d < 59 {
		t.Fatalf("jupiter dig at Asc got %v", d)
	}
	if d := shadbala.DigVirupa(ephemeris.Mercury, asc, asc, mc); d < 59 {
		t.Fatalf("mercury dig at Asc got %v", d)
	}
	if d := shadbala.DigVirupa(ephemeris.Sun, mc, asc, mc); d < 59 {
		t.Fatalf("sun dig at MC got %v", d)
	}
	if d := shadbala.DigVirupa(ephemeris.Moon, ic, asc, mc); d < 59 {
		t.Fatalf("moon dig at IC got %v", d)
	}
}

func TestKendradi(t *testing.T) {
	if shadbala.KendradiVirupa(1) != 60 || shadbala.KendradiVirupa(2) != 30 || shadbala.KendradiVirupa(3) != 15 {
		t.Fatal("kendradi table")
	}
}
