package electional

import (
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestChaturmasCacheKeyCoordRounding(t *testing.T) {
	a := chaturmasCacheKey{
		year: 2026,
		lat:  domain.FormatCoord6(27.7172001),
		lon:  domain.FormatCoord6(85.3240001),
		tz:   "Asia/Kathmandu",
		ayanamsa: ephemeris.AyanamsaLahiri,
	}
	b := chaturmasCacheKey{
		year: 2026,
		lat:  domain.FormatCoord6(27.7172004),
		lon:  domain.FormatCoord6(85.3240004),
		tz:   "Asia/Kathmandu",
		ayanamsa: ephemeris.AyanamsaLahiri,
	}
	if a != b {
		t.Fatalf("%+v vs %+v", a, b)
	}
}

func TestEclipseBSYearKeyCoordRounding(t *testing.T) {
	a := eclipseBSYearKey{
		bsYear: 2082,
		lat:    domain.FormatCoord6(27.7172001),
		lon:    domain.FormatCoord6(85.3240001),
		tz:     "Asia/Kathmandu",
		ayanamsa: ephemeris.AyanamsaLahiri,
	}
	b := eclipseBSYearKey{
		bsYear: 2082,
		lat:    domain.FormatCoord6(27.7172004),
		lon:    domain.FormatCoord6(85.3240004),
		tz:     "Asia/Kathmandu",
		ayanamsa: ephemeris.AyanamsaLahiri,
	}
	if a != b {
		t.Fatalf("%+v vs %+v", a, b)
	}
}
