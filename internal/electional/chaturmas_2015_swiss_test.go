//go:build swiss

package electional_test

import (
	"context"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestFindChaturmasBoundsDelhi2015SkipsAdhika(t *testing.T) {
	ps := &panchang.Service{Eph: openSwiss(t)}
	loc := domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"}
	b, err := electional.FindChaturmasBounds(context.Background(), ps, loc, 2015, ephemeris.AyanamsaLahiri)
	if err != nil {
		t.Fatal(err)
	}
	start := b.Start.Format("2006-01-02")
	u, err := ps.Udaya(context.Background(), panchang.DailyRequest{Location: loc, Date: b.Start, Ayanamsa: ephemeris.AyanamsaLahiri})
	if err != nil {
		t.Fatal(err)
	}
	if u.LunarMonth.Adhika {
		t.Fatalf("Devshayani %s landed in adhika month", start)
	}
	if end := b.End.Format("2006-01-02"); start != "2015-07-27" || end != "2015-11-22" {
		t.Fatalf("2015 Chaturmas=%s to %s want 2015-07-27 to 2015-11-22", start, end)
	}
}
