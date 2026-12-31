//go:build swiss

package electional_test

import (
	"context"
	"errors"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestChaturmasBoundsByLatitude(t *testing.T) {
	ps := &panchang.Service{Eph: openSwiss(t)}
	for _, tc := range []struct {
		name     string
		lat, lon float64
		tz       string
		refused  bool
	}{
		{"Tromso", 69.65, 18.96, "Europe/Oslo", true},
		{"Rovaniemi", 66.50, 25.73, "Europe/Helsinki", true},
		{"Utqiagvik", 71.29, -156.79, "America/Anchorage", true},
		{"Fairbanks", 64.84, -147.72, "America/Anchorage", false},
		{"Reykjavik", 64.14, -21.90, "Atlantic/Reykjavik", false},
	} {
		loc := domain.Location{Latitude: tc.lat, Longitude: tc.lon, Timezone: tc.tz}
		_, err := electional.FindChaturmasBounds(context.Background(), ps, loc, 2026, ephemeris.AyanamsaLahiri)
		if refused := errors.Is(err, electional.ErrHighLatitude); refused != tc.refused || (err != nil) != tc.refused {
			t.Errorf("%s: err=%v want refused=%v", tc.name, err, tc.refused)
		}
	}
}
