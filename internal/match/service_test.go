package match_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
)

func TestServiceCompute(t *testing.T) {
	ks := &kundali.Service{Eph: fake.New()}
	svc := &match.Service{Charts: ks}
	boy := kundali.Request{
		Location:  domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	}
	girl := kundali.Request{
		Location:  domain.Location{Latitude: 19.07, Longitude: 72.87, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1992, 8, 20, 14, 0, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	}
	res, err := svc.Compute(context.Background(), boy, girl)
	if err != nil {
		t.Fatal(err)
	}
	if res.Maximum <= 0 {
		t.Fatalf("%+v", res)
	}
}

func TestServiceRequiresCaster(t *testing.T) {
	_, err := (&match.Service{}).Compute(context.Background(), kundali.Request{}, kundali.Request{})
	if err == nil {
		t.Fatal("expected error")
	}
}
