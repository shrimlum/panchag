package planets_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/planets"
)

func TestSignIngressDetection(t *testing.T) {
	fe := fake.New()
	fe.SunLon0 = 28 // near end of Aries if BaseJD...
	fe.SunSpeed = 1.0
	fe.BaseJD = ephemeris.TimeToJulianDay(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	svc := &planets.Service{Eph: fe}
	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	evs, err := svc.Events(context.Background(), planets.RangeRequest{
		From: from, To: from.AddDate(0, 0, 10), Ayanamsa: ephemeris.AyanamsaLahiri, Step: 12 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range evs {
		if e.Type == planets.EventSankranti {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected sankranti in %+v", evs)
	}
}
