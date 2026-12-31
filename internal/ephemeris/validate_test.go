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

func TestValidateLocationRejectsBadAltitude(t *testing.T) {
	t.Parallel()
	cases := []domain.Location{
		{Latitude: 27, Longitude: 85, Altitude: math.NaN()},
		{Latitude: 27, Longitude: 85, Altitude: math.Inf(1)},
		{Latitude: 27, Longitude: 85, Altitude: 1e9},
		{Latitude: 27, Longitude: 85, Altitude: -501},
	}
	for _, loc := range cases {
		if err := ephemeris.ValidateLocation(loc); err == nil {
			t.Fatalf("expected invalid altitude for %+v", loc)
		}
	}
	if err := ephemeris.ValidateLocation(domain.Location{Latitude: 27.7, Longitude: 85.3, Altitude: 1400}); err != nil {
		t.Fatal(err)
	}
}
