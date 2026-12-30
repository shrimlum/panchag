//go:build swiss

package swe_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris/swe"
)

func TestOpenRejectsMissingEphemerisFiles(t *testing.T) {
	eph, err := swe.Open("/nonexistent-swisseph-ephe")
	if err == nil {
		_ = eph.Close()
		t.Fatal("expected missing Swiss ephemeris files to fail Open")
	}
}
