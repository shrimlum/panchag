//go:build cgo && swiss

package shadbala_test

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/sankranti"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestShadbalaBPSSwissShape(t *testing.T) {
	eph, err := swe.Open("")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	svc := &shadbala.Service{Eph: eph, Charts: &kundali.Service{Eph: eph}, Sankranti: &sankranti.Service{Eph: eph}}
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.Compute(context.Background(), shadbala.Request{
		Location:  domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, kolkata),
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

func drikDelhiPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "shadbala", "drik_delhi_1990.json")
}

func TestShadbalaDrikDelhi1990(t *testing.T) {
	raw, err := os.ReadFile(drikDelhiPath(t))
	if err != nil {
		t.Fatal(err)
	}
	var pin struct {
		Tolerance struct {
			Sthana     float64 `json:"sthana"`
			Dig        float64 `json:"dig"`
			Kala       float64 `json:"kala"`
			Cheshta    float64 `json:"cheshta"`
			Naisargika float64 `json:"naisargika"`
			Drik       float64 `json:"drik"`
			Total      float64 `json:"total"`
		} `json:"tolerance"`
		Planets map[string]struct {
			Sthana     *float64 `json:"sthana"`
			Dig        *float64 `json:"dig"`
			Kala       *float64 `json:"kala"`
			Cheshta    *float64 `json:"cheshta"`
			Naisargika *float64 `json:"naisargika"`
			Drik       *float64 `json:"drik"`
			Total      *float64 `json:"total"`
		} `json:"planets"`
	}
	if err := json.Unmarshal(raw, &pin); err != nil {
		t.Fatal(err)
	}

	eph, err := swe.Open("")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	svc := &shadbala.Service{Eph: eph, Charts: &kundali.Service{Eph: eph}, Sankranti: &sankranti.Service{Eph: eph}}
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.Compute(context.Background(), shadbala.Request{
		Location:  domain.Location{Latitude: 28.6139, Longitude: 77.2090, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, kolkata),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}

	by := map[string]shadbala.PlanetStrength{}
	for _, p := range res.Planets {
		by[p.Planet] = p
	}
	near := func(got, want, tol float64) bool {
		// Compare at Drik's published hundredths to avoid float edge on exact ±tol.
		g := math.Round(got*100) / 100
		w := math.Round(want*100) / 100
		return math.Abs(g-w) <= tol+1e-9
	}
	for name, want := range pin.Planets {
		p, ok := by[name]
		if !ok {
			t.Fatalf("missing planet %s", name)
		}
		c := p.Components
		check := func(label string, got float64, w *float64, tol float64) {
			if w == nil {
				return
			}
			if !near(got, *w, tol) {
				t.Errorf("%s %s got %.2f want %.2f ±%.0f", name, label, got, *w, tol)
			}
		}
		check("sthana", c.Sthana, want.Sthana, pin.Tolerance.Sthana)
		check("dig", c.Dig, want.Dig, pin.Tolerance.Dig)
		check("kala", c.Kala, want.Kala, pin.Tolerance.Kala)
		check("cheshta", c.Cheshta, want.Cheshta, pin.Tolerance.Cheshta)
		check("naisargika", c.Naisargika, want.Naisargika, pin.Tolerance.Naisargika)
		check("drik", c.Drik, want.Drik, pin.Tolerance.Drik)
		check("total", c.Total, want.Total, pin.Tolerance.Total)
	}
}
