package shadbala_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestCompute(t *testing.T) {
	svc := &shadbala.Service{Eph: fake.New()}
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
