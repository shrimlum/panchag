package api

import (
	"errors"
	"fmt"
	"testing"

	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/places"
)

func TestClientMessage(t *testing.T) {
	cases := []struct {
		err  error
		want string
		ok   bool
	}{
		{errString("lat required (float)"), "lat required (float)", true},
		{places.ErrQueryRequired, "query required", true},
		{domain.ErrUnsupportedAyanamsa, "unsupported ayanamsa", true},
		{domain.ErrInvalidLocation, "invalid location", true},
		{bs.ErrOutOfRange, "bs date out of supported range", true},
		{fmt.Errorf("%w: year 1", bs.ErrOutOfRange), "bs date out of supported range", true},
		{errors.New("mystery"), "", false},
	}
	for _, tc := range cases {
		got, ok := clientMessage(tc.err)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("err=%v: got (%q,%v) want (%q,%v)", tc.err, got, ok, tc.want, tc.ok)
		}
	}
}

func TestCalcClientMessage(t *testing.T) {
	polar := fmt.Errorf("%w: %w", electional.ErrHighLatitude, domain.ErrNoSunrise)
	if msg, ok := calcClientMessage(polar); !ok || msg != "high latitudes are not supported for this purpose" {
		t.Fatalf("high latitude: %q %v", msg, ok)
	}
	msg, ok := calcClientMessage(domain.ErrNoSunrise)
	if !ok || msg != "no sunrise for location/date" {
		t.Fatalf("got %q %v", msg, ok)
	}
	wrapped := fmt.Errorf("%w: polar night", domain.ErrNoSunset)
	msg, ok = calcClientMessage(wrapped)
	if !ok || msg != "no sunset for location/date" {
		t.Fatalf("got %q %v", msg, ok)
	}
}
