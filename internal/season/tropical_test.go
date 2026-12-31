package season

import (
	"context"
	"fmt"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

type stubEph struct {
	sidereal float64
	aya      float64
}

func (s stubEph) Positions(_ context.Context, _ domain.JulianDay, _ ephemeris.Ayanamsa, bodies []ephemeris.Body) ([]ephemeris.Position, error) {
	out := make([]ephemeris.Position, 0, len(bodies))
	for _, b := range bodies {
		lon := 0.0
		if b == ephemeris.Sun {
			lon = s.sidereal
		}
		out = append(out, ephemeris.Position{Body: b, Longitude: ephemeris.Norm360(lon)})
	}
	return out, nil
}

func (s stubEph) AyanamsaDegrees(_ context.Context, _ domain.JulianDay, _ ephemeris.Ayanamsa) (float64, error) {
	return s.aya, nil
}

func TestEphTropicalSun(t *testing.T) {
	adap := NewEphTropicalSun(stubEph{sidereal: 100, aya: 24.2})
	lon, err := adap.TropicalSunLongitude(context.Background(), 2460000.5)
	if err != nil {
		t.Fatal(err)
	}
	want := ephemeris.Norm360(100 + 24.2)
	if lon != want {
		t.Fatalf("lon=%v want %v", lon, want)
	}
}

func TestEphTropicalSunNil(t *testing.T) {
	adap := NewEphTropicalSun(nil)
	_, err := adap.TropicalSunLongitude(context.Background(), 0)
	if err == nil {
		t.Fatal("expected error")
	}
	_ = fmt.Sprintf("%v", err)
}
