// Package domain holds shared value types used across panchang packages.
package domain

import (
	"fmt"
	"time"
)

// JulianDay is a Julian Day number in the UTC time scale (not TT/ET).
type JulianDay float64

// Location is an observer position on Earth.
type Location struct {
	Latitude  float64 // degrees, +N
	Longitude float64 // degrees, +E
	Altitude  float64 // meters
	Timezone  string  // IANA name, e.g. "America/New_York"
}

// Interval is a half-open time span [Start, End) in UTC.
type Interval struct {
	Start time.Time
	End   time.Time
}

func (i Interval) Duration() time.Duration {
	return i.End.Sub(i.Start)
}

func (i Interval) ElapsedPercent(at time.Time) float64 {
	total := i.Duration().Seconds()
	if total <= 0 {
		return 0
	}
	elapsed := at.Sub(i.Start).Seconds()
	if elapsed < 0 {
		return 0
	}
	if elapsed > total {
		return 100
	}
	return 100 * elapsed / total
}

// LoadLocation resolves an IANA timezone or returns an error.
func LoadLocation(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("load timezone %q: %w", name, err)
	}
	return loc, nil
}
