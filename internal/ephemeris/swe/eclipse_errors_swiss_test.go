//go:build cgo && swiss

package swe

import (
	"context"
	"os"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
)

// Solar and lunar searches are checked apart: through FindEclipses, one failing
// would hide the other swallowing its error.
func TestEclipseSearchesReportEphemerisFailure(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	c := eph.(*Client)
	const far = domain.JulianDay(1e8) // outside every ephemeris file
	if got, err := c.findSolarGlobal(context.Background(), far, far+400); err == nil {
		t.Errorf("solar: got %d eclipses and no error", len(got))
	}
	if got, err := c.findLunarGlobal(context.Background(), far, far+400); err == nil {
		t.Errorf("lunar: got %d eclipses and no error", len(got))
	}
}
