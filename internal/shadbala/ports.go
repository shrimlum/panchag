package shadbala

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// ChartCaster casts a janma kundali (injected for DIP / tests).
type ChartCaster interface {
	Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error)
}

// SankrantiFinder locates saura-month / Mesha sankranti for Kala Abda+Masa lords.
type SankrantiFinder interface {
	PrevIngress(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*sankranti.Ingress, error)
}

// DeclinationProvider returns true equatorial declination (degrees) for Ayana Bala.
type DeclinationProvider interface {
	Declination(ctx context.Context, jd domain.JulianDay, b ephemeris.Body) (float64, error)
}

// ApsidesProvider returns sidereal aphelion (seeghrocha) and heliocentric longitude.
type ApsidesProvider interface {
	Aphelion(ctx context.Context, jd domain.JulianDay, b ephemeris.Body, aya ephemeris.Ayanamsa) (float64, error)
	HelioLongitude(ctx context.Context, jd domain.JulianDay, b ephemeris.Body, aya ephemeris.Ayanamsa) (float64, error)
}
