//go:build cgo && swiss

package swe_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
)

// farJD is far outside every ephemeris file, so Swiss calls must fail.
const farJD = domain.JulianDay(1e8)

func openTestEphe(t *testing.T) ephemeris.Ephemeris {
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

func TestRiseReportsEphemerisFailureNotPolarDay(t *testing.T) {
	eph := openTestEphe(t)
	delhi := domain.Location{Latitude: 28.61, Longitude: 77.21}
	_, err := eph.Sunrise(context.Background(), delhi, farJD)
	if err == nil {
		t.Fatal("expected an error outside the ephemeris range")
	}
	if errors.Is(err, domain.ErrNoSunrise) {
		t.Fatalf("ephemeris failure reported as polar day: %v", err)
	}
}

func TestRiseReportsMidnightSun(t *testing.T) {
	eph := openTestEphe(t)
	jd, err := ephemeris.CivilDateStartJD(2026, 6, 21, "Europe/Oslo")
	if err != nil {
		t.Fatal(err)
	}
	tromso := domain.Location{Latitude: 69.65, Longitude: 18.96, Timezone: "Europe/Oslo"}
	if _, err := eph.Sunrise(context.Background(), tromso, jd); !errors.Is(err, domain.ErrNoSunrise) {
		t.Fatalf("err=%v want ErrNoSunrise", err)
	}
}

// A damaged data file must stop startup.
func TestOpenRejectsDamagedEphemeris(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sepl_18.se1"), []byte("not an ephemeris"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SE_EPHE_PATH", dir) // the library prefers this over the Open argument
	assertOpenFails(t, dir)
}

// When SE_EPHE_PATH points elsewhere, the library ignores the good directory and
// silently uses a lower-precision model.
func TestOpenRejectsFallbackEphemeris(t *testing.T) {
	good := os.Getenv("SE_EPHE_PATH")
	if good == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	t.Setenv("SE_EPHE_PATH", t.TempDir())
	assertOpenFails(t, good)
}

func assertOpenFails(t *testing.T, dir string) {
	t.Helper()
	eph, err := swe.Open(dir)
	if err == nil {
		_ = eph.Close()
		t.Fatal("Open accepted an unusable ephemeris")
	}
}
