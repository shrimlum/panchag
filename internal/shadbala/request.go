package shadbala

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Request mirrors kundali birth input.
type Request struct {
	Location  domain.Location
	BirthTime time.Time
	Ayanamsa  ephemeris.Ayanamsa
}

var shadbalaBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn,
}

// Classical required strength (rupas / virupas).
var requiredRupa = map[ephemeris.Body]float64{
	ephemeris.Sun: 6.5, ephemeris.Moon: 6.0, ephemeris.Mars: 5.0,
	ephemeris.Mercury: 7.0, ephemeris.Jupiter: 6.5, ephemeris.Venus: 5.5,
	ephemeris.Saturn: 5.0,
}
