//go:build cgo && swiss

package panchang_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// drikCase is one fixture with its parsed inputs.
type drikCase struct {
	f    drikFixture
	loc  domain.Location
	date time.Time
	aya  ephemeris.Ayanamsa
}

func newDrikCase(t *testing.T, f drikFixture) drikCase {
	t.Helper()
	date, _ := time.Parse("2006-01-02", f.Date)
	aya, err := ephemeris.ParseAyanamsa(f.Ayanamsa)
	if err != nil {
		t.Fatal(err)
	}
	return drikCase{
		f:    f,
		date: date,
		aya:  aya,
		loc: domain.Location{
			Latitude: f.Location.Lat, Longitude: f.Location.Lon,
			Altitude: f.Location.Alt, Timezone: f.Location.Tz,
		},
	}
}

// tolerance converts fixture seconds, using def when unset.
func tolerance(seconds int, def time.Duration) time.Duration {
	if seconds == 0 {
		return def
	}
	return time.Duration(seconds) * time.Second
}

func (c drikCase) muhurtaTol() time.Duration {
	nishita := tolerance(c.f.Tolerances.NishitaSeconds, 120*time.Second)
	return tolerance(c.f.Tolerances.MuhurtaSeconds, nishita)
}

func (c drikCase) yogaTol() time.Duration {
	return tolerance(c.f.Tolerances.YogaSeconds, c.muhurtaTol())
}

// checkClock compares a local clock pin; an empty want is not checked.
func (c drikCase) checkClock(t *testing.T, label string, got time.Time, want string, tol time.Duration) {
	t.Helper()
	if want == "" {
		return
	}
	tz := c.f.Location.Tz
	if d := localClockDiff(t, got, tz, want); d > tol {
		t.Errorf("%s delta %v > %v (got %v local)", label, d, tol, got.In(mustLoc(t, tz)))
	}
}

// checkClockPtr is checkClock for optional times; a pinned but nil time fails.
func (c drikCase) checkClockPtr(t *testing.T, label string, got *time.Time, want string, tol time.Duration) {
	t.Helper()
	if want == "" {
		return
	}
	if got == nil {
		t.Errorf("missing %s", label)
		return
	}
	c.checkClock(t, label, *got, want, tol)
}
