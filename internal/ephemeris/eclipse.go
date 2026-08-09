package ephemeris

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

// EclipseKind is solar or lunar.
type EclipseKind string

const (
	EclipseSolar EclipseKind = "solar"
	EclipseLunar EclipseKind = "lunar"
)

// EclipseEvent is a precise eclipse from an EclipseFinder backend.
type EclipseEvent struct {
	Kind      EclipseKind
	Peak      time.Time
	Longitude float64 // optional; 0 if unknown
	Detail    string
	Partial   bool
	Total     bool
}

// EclipseFinder finds global eclipses in a time range (Swiss when_* API).
type EclipseFinder interface {
	FindEclipses(ctx context.Context, from, to domain.JulianDay) ([]EclipseEvent, error)
}
