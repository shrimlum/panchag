package api

import (
	"errors"
	"net/http"

	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/places"
)

// writeRequestErr responds with 400 using a stable client message when possible.
// Unknown errors get a generic message; details stay in the server log.
func (s *Server) writeRequestErr(w http.ResponseWriter, err error) {
	if msg, ok := clientMessage(err); ok {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	writeErr(w, http.StatusBadRequest, "invalid request")
	s.logInternal("request", err)
}

// writeCalcErr maps known domain failures to stable 400s; everything else is a sanitized 500.
func (s *Server) writeCalcErr(w http.ResponseWriter, op string, err error) {
	if msg, ok := calcClientMessage(err); ok {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	writeErr(w, http.StatusInternalServerError, "internal error")
	s.logInternal(op, err)
}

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

func calcClientMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, domain.ErrNoSunrise):
		return "no sunrise for location/date", true
	case errors.Is(err, domain.ErrNoSunset):
		return "no sunset for location/date", true
	case errors.Is(err, domain.ErrNoMoonrise):
		return "no moonrise for location/date", true
	case errors.Is(err, domain.ErrNoMoonset):
		return "no moonset for location/date", true
	case errors.Is(err, domain.ErrInvalidLocation):
		return "invalid location", true
	case errors.Is(err, domain.ErrUnsupportedAyanamsa):
		return "unsupported ayanamsa", true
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
