//go:build !cgo || !swiss

package swe

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Open returns an error unless built with CGO and -tags swiss.
func Open(ephePath string) (ephemeris.Ephemeris, error) {
	return nil, fmt.Errorf("swiss ephemeris adapter not linked (build with CGO_ENABLED=1 -tags swiss); ephePath=%q", ephePath)
}
