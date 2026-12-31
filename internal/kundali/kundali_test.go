package kundali_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/kundali"
)

func TestCast(t *testing.T) {
	svc := &kundali.Service{Eph: fake.New()}
	res, err := svc.Cast(context.Background(), kundali.Request{
		Location: domain.Location{Latitude: 28.6, Longitude: 77.2, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
		IncludeVargas: true,
		IncludeDasha:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.LagnaSign == "" || len(res.Planets) != 9 {
		t.Fatalf("%+v", res)
	}
	if res.Vargas["D9"] == nil {
		t.Fatal("missing D9")
	}
	if res.Vargas["D60"] == nil {
		t.Fatal("missing D60")
	}
	if res.Dasha == nil || res.Dasha.Mahadasha.Lord == "" {
		t.Fatal("missing dasha")
	}
	if res.Dasha.Sookshmadasha.Lord == "" {
		t.Fatal("missing sookshmadasha")
	}
	if len(res.Dasha.Mahadashas) == 0 {
		t.Fatal("missing mahadashas tree")
	}
}
