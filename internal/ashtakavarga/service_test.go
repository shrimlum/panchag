package ashtakavarga_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/kundali"
)

func TestServiceCompute(t *testing.T) {
	ks := &kundali.Service{Eph: fake.New()}
	svc := &ashtakavarga.Service{Charts: ks}
	res, err := svc.Compute(context.Background(), kundali.Request{
		Location:  domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
		BirthTime: time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC),
		Ayanamsa:  ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.SAVTotal <= 0 {
		t.Fatalf("%+v", res)
	}
}

func TestServiceRequiresCaster(t *testing.T) {
	svc := &ashtakavarga.Service{}
	_, err := svc.Compute(context.Background(), kundali.Request{})
	if err == nil {
		t.Fatal("expected error")
	}
}
