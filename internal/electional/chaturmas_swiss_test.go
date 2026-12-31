//go:build swiss

package electional_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestFindChaturmasBoundsDelhi2026(t *testing.T) {
	ps := &panchang.Service{Eph: openSwiss(t)}
	loc := domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"}
	ctx := context.Background()

	b, err := electional.FindChaturmasBounds(ctx, ps, loc, 2026, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatalf("FindChaturmasBounds: %v", err)
	}
	startDate := b.Start.Format("2006-01-02")
	endDate := b.End.Format("2006-01-02")
	if startDate != "2026-07-25" {
		t.Fatalf("Devshayani=%s want 2026-07-25", startDate)
	}
	if endDate != "2026-11-20" {
		t.Fatalf("Devutthani=%s want 2026-11-20", endDate)
	}

	// Marriage should be blocked during Chaturmas but allowed after Devutthani.
	mid := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	if !electional.InChaturmas(mid, b) {
		t.Fatal("Sep 2026 should be in Chaturmas")
	}
	after := time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)
	if electional.InChaturmas(after, b) {
		t.Fatal("Nov 21 2026 should be after Chaturmas")
	}
}
