package sankranti

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Observes reports whether ingress falls on the same local civil Y-M-D as dayStart.
func Observes(ingress, dayStart time.Time) bool {
	loc := dayStart.Location()
	if loc == nil {
		loc = time.UTC
	}
	iy, im, id := ingress.In(loc).Date()
	dy, dm, dd := dayStart.In(loc).Date()
	return iy == dy && im == dm && id == dd
}

// ObservesMakara: daytime transit → that day; after sunset → next sunrise’s civil day.
func ObservesMakara(ingress time.Time, w DayWindows) bool {
	if w.Sunrise.IsZero() || w.Sunset.IsZero() {
		return false
	}
	if !ingress.Before(w.Sunrise) && !ingress.After(w.Sunset) {
		return true
	}
	if !w.PrevSunset.IsZero() && !ingress.Before(w.PrevSunset) && ingress.Before(w.Sunrise) {
		return true
	}
	return false
}

// ObservesIngress chooses Makara sunset-school vs civil-date listing.
func ObservesIngress(ing *Ingress, dayStart time.Time, w DayWindows) bool {
	if ing == nil {
		return false
	}
	if ing.IntoSign == 10 { // Makara
		return ObservesMakara(ing.Time, w)
	}
	return Observes(ing.Time, dayStart)
}

// ObservationCivilDate returns the civil Y-M-D (timezone of loc) that observes ingress.
// Makara uses the sunset/Punya rule; other signs use the transit civil date.
func (s *Service) ObservationCivilDate(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, ing *Ingress) (time.Time, error) {
	_ = aya
	tz := loc.Timezone
	if tz == "" {
		tz = "UTC"
	}
	locTZ, err := domain.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	local := ing.Time.In(locTZ)
	y, m, d := local.Date()
	dayStart := time.Date(y, m, d, 0, 0, 0, 0, locTZ)
	if ing.IntoSign != 10 {
		return dayStart, nil
	}
	w, err := s.RiseSetWindows(ctx, loc, dayStart)
	if err != nil {
		return dayStart, nil
	}
	if ObservesMakara(ing.Time, w) {
		return dayStart, nil
	}
	if local.After(w.Sunset) {
		return dayStart.AddDate(0, 0, 1), nil
	}
	return dayStart, nil
}
