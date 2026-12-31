package panchang

import (
	"context"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// DailyComputer computes daily panchang.
type DailyComputer interface {
	Daily(ctx context.Context, req DailyRequest) (*DailyResult, error)
}

// UdayaComputer computes the sunrise tithi snapshot used by festival gates.
type UdayaComputer interface {
	Udaya(ctx context.Context, req DailyRequest) (*UdayaResult, error)
}

// Backend supplies daily panchang and ephemeris (festival nishita sampling).
type Backend interface {
	DailyComputer
	Ephemeris() ephemeris.Ephemeris
}

// Ephemeris returns the underlying ephemeris port.
func (s *Service) Ephemeris() ephemeris.Ephemeris {
	if s == nil {
		return nil
	}
	return s.Eph
}
