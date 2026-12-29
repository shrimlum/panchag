package ephemeris_test

import (
	"math"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestValidateLocationRejectsNaNAndInf(t *testing.T) {
	t.Parallel()
	cases := []domain.Location{
		{Latitude: math.NaN(), Longitude: 85, Timezone: "UTC"},
		{Latitude: 27, Longitude: math.NaN(), Timezone: "UTC"},
		{Latitude: math.Inf(1), Longitude: 85, Timezone: "UTC"},
		{Latitude: 27, Longitude: math.Inf(-1), Timezone: "UTC"},
	}
	for _, loc := range cases {
		if err := ephemeris.ValidateLocation(loc); err == nil {
			t.Fatalf("expected invalid location for %+v", loc)
		}
	}
}

func TestValidateLocationAcceptsFiniteBounds(t *testing.T) {
	t.Parallel()
	if err := ephemeris.ValidateLocation(domain.Location{Latitude: 27.7, Longitude: 85.3}); err != nil {
		t.Fatal(err)
	}
}
