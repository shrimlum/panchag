package domain

import "errors"

var (
	// ErrNoSunrise is returned when sunrise cannot be computed (e.g. polar day/night).
	ErrNoSunrise = errors.New("no sunrise for location/date")
	// ErrNoSunset is returned when sunset cannot be computed.
	ErrNoSunset = errors.New("no sunset for location/date")
	// ErrNoMoonrise is returned when moonrise cannot be computed.
	ErrNoMoonrise = errors.New("no moonrise for location/date")
	// ErrNoMoonset is returned when moonset cannot be computed.
	ErrNoMoonset = errors.New("no moonset for location/date")
	// ErrInvalidLocation is returned for out-of-range coordinates.
	ErrInvalidLocation = errors.New("invalid location")
	// ErrUnsupportedAyanamsa is returned for unknown ayanamsa modes.
	ErrUnsupportedAyanamsa = errors.New("unsupported ayanamsa")
)
