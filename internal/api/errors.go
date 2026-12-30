package api

import (
	"errors"

	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/places"
)

// clientMessage maps known sentinel / parse errors to stable client-facing strings.
func clientMessage(err error) (string, bool) {
	var es errString
	if errors.As(err, &es) {
		return string(es), true
	}
	switch {
	case errors.Is(err, places.ErrQueryRequired):
		return "query required", true
	case errors.Is(err, domain.ErrUnsupportedAyanamsa):
		return "unsupported ayanamsa", true
	case errors.Is(err, domain.ErrInvalidLocation):
		return "invalid location", true
	case errors.Is(err, bs.ErrOutOfRange):
		return "bs date out of supported range", true
	case errors.Is(err, electional.ErrHighLatitude): // wraps ErrNoSunrise; keep first
		return electional.ErrHighLatitude.Error(), true
	case errors.Is(err, domain.ErrNoSunrise):
		return "no sunrise for location/date", true
	case errors.Is(err, domain.ErrNoSunset):
		return "no sunset for location/date", true
	case errors.Is(err, domain.ErrNoMoonrise):
		return "no moonrise for location/date", true
	case errors.Is(err, domain.ErrNoMoonset):
		return "no moonset for location/date", true
	case errors.Is(err, electional.ErrBirthDateRequired):
		return err.Error(), true
	case errors.Is(err, electional.ErrUnknownPurpose):
		return err.Error(), true
	case errors.Is(err, electional.ErrUnsupportedMonthPurpose):
		return err.Error(), true
	default:
		return "", false
	}
}

// calcClientMessage is retained as an alias for callers/tests; prefer clientMessage.
func calcClientMessage(err error) (string, bool) {
	return clientMessage(err)
}
