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

// EclipseType is the eclipse classification.
type EclipseType string

const (
	EclipseTypeTotal     EclipseType = "total"
	EclipseTypeAnnular   EclipseType = "annular"
	EclipseTypeHybrid    EclipseType = "hybrid"
	EclipseTypePartial   EclipseType = "partial"
	EclipseTypePenumbral EclipseType = "penumbral"
	EclipseTypeNone      EclipseType = "none"
)

// EclipseSearch is input for EclipseFinder.
type EclipseSearch struct {
	From     domain.JulianDay
	To       domain.JulianDay
	Location *domain.Location // nil → global only
}

// EclipseContacts holds named contact instants (UTC).
type EclipseContacts struct {
	Max             time.Time
	First           *time.Time
	Second          *time.Time
	Third           *time.Time
	Fourth          *time.Time
	PenumbralFirst  *time.Time // lunar only (SE tret[6])
	PenumbralFourth *time.Time // lunar only (SE tret[7])
}

// EclipseLocal is observer-specific visibility at peak.
type EclipseLocal struct {
	Visible     bool
	Type        EclipseType // type as seen at location (may differ from global)
	Magnitude   float64
	Obscuration float64 // solar: fraction of disc covered
	SunAlt      float64 // solar: true altitude at max (degrees)
	MoonAlt     float64 // lunar: true altitude at max (degrees)
	Contacts    EclipseContacts
}

// EclipseEvent is a precise eclipse from an EclipseFinder backend.
type EclipseEvent struct {
	Kind      EclipseKind
	Type      EclipseType
	Peak      time.Time
	Partial   bool
	Total     bool
	Annular   bool
	Penumbral bool
	Longitude float64 // optional; geometry fallback or future use
	Detail    string
	Contacts  EclipseContacts // global begin/end from when_* (optional)
	Local     *EclipseLocal   // nil when no location in search
}

// EclipseFinder finds eclipses in a time range (Swiss when_* API).
type EclipseFinder interface {
	FindEclipses(ctx context.Context, req EclipseSearch) ([]EclipseEvent, error)
}
