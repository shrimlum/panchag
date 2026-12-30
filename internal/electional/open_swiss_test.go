//go:build swiss

package electional_test

import (
	"os"
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
)

// openSwiss skips only when no data path is configured; a broken setup fails.
func openSwiss(t *testing.T) ephemeris.Ephemeris {
	t.Helper()
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eph.Close() })
	return eph
}
