// Package sankranti finds nirayana Sun ingresses and saura (solar) months.
//
// Most sankranti festival days follow the local civil Y-M-D of the ingress
// moment (Drik Mesha/Kanya listing). Makara (Maghe) uses Drik’s sunset rule:
// daytime transit → that civil day; after sunset → next sunrise’s civil day.
package sankranti

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	schemeNirayanaBS = "nirayana_bs_saura"
	coarseStep       = 6 * time.Hour
	searchHorizon    = 40 * 24 * time.Hour
)

// Ingress is a precise Sun sign entry (sankranti moment).
type Ingress struct {
	Time        time.Time `json:"time"`
	IntoSign    int       `json:"into_sign"` // 1–12 Mesha…Meena
	FromSign    int       `json:"from_sign"`
	Rashi       string    `json:"rashi"`
	RashiSA     string    `json:"rashi_sa"`
	NameNP      string    `json:"name_np"`
	NameEN      string    `json:"name_en"`
	PrimaryName string    `json:"primary_name"`
	CommonNames []string  `json:"common_names,omitempty"`
	Longitude   float64   `json:"longitude"`
}

// SauraMonth is the solar month for a civil day, defined by its opening sankranti.
type SauraMonth struct {
	Number         int     `json:"number"`
	Rashi          string  `json:"rashi"`
	RashiSA        string  `json:"rashi_sa"`
	NameEN         string  `json:"name_en"`
	NameNP         string  `json:"name_np"`
	Day            int     `json:"day"`
	IsSankrantiDay bool    `json:"is_sankranti_day"`
	Sankranti      Ingress `json:"sankranti"`
	Scheme         string  `json:"scheme"`
}

// DayInfo is solar-month context for one civil panchang day.
type DayInfo struct {
	SolarMonth    SauraMonth `json:"solar_month"`
	NextSankranti *Ingress   `json:"next_sankranti,omitempty"`
}

// Service computes sankranti from an Ephemeris port.
type Service struct {
	Eph ephemeris.Ephemeris
}

// DayWindows holds local rise/set for observance checks.
type DayWindows struct {
	Sunrise     time.Time
	Sunset      time.Time
	NextSunrise time.Time
	PrevSunset  time.Time
}

// Observes reports whether ingress falls on the same local civil Y-M-D as
// dayStart (midnight in the location timezone). Used for non-Makara sankrantis
// (Drik Mesha/Kanya festival listing = transit civil date).
func Observes(ingress, dayStart time.Time) bool {
	loc := dayStart.Location()
	if loc == nil {
		loc = time.UTC
	}
	iy, im, id := ingress.In(loc).Date()
	dy, dm, dd := dayStart.In(loc).Date()
	return iy == dy && im == dm && id == dd
}

// ObservesMakara reports Makara (Maghe) festival / Magh-1 observation for a
// civil day using Drik’s sunset rule: daytime transit → that day; after sunset
// → next sunrise’s civil day (Punya Kaal postponed until next sunrise).
func ObservesMakara(ingress time.Time, w DayWindows) bool {
	if w.Sunrise.IsZero() || w.Sunset.IsZero() {
		return false
	}
	// Daytime: [sunrise, sunset] on this civil day.
	if !ingress.Before(w.Sunrise) && !ingress.After(w.Sunset) {
		return true
	}
	// After previous sunset and before this sunrise → observe this morning.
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

// NextIngress finds the next Sun sign crossing at or after from.
func (s *Service) NextIngress(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*Ingress, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("sankranti: nil ephemeris")
	}
	t0 := from
	lon0, err := s.sunLon(ctx, t0, aya)
	if err != nil {
		return nil, err
	}
	sign0, _ := anga.SignFromLongitude(lon0)
	prevT, prevLon := t0, lon0
	for t := t0.Add(coarseStep); t.Before(t0.Add(searchHorizon)); t = t.Add(coarseStep) {
		lon, err := s.sunLon(ctx, t, aya)
		if err != nil {
			return nil, err
		}
		sign, _ := anga.SignFromLongitude(lon)
		if sign != sign0 {
			return s.refineCrossing(ctx, prevT, prevLon, t, lon, sign0, sign, aya)
		}
		prevT, prevLon = t, lon
	}
	return nil, fmt.Errorf("sankranti: no ingress within %v", searchHorizon)
}

// PrevIngress finds the most recent Sun sign crossing strictly before from.
func (s *Service) PrevIngress(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*Ingress, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("sankranti: nil ephemeris")
	}
	t1 := from
	lon1, err := s.sunLon(ctx, t1, aya)
	if err != nil {
		return nil, err
	}
	sign1, _ := anga.SignFromLongitude(lon1)
	nextT, nextLon := t1, lon1
	for t := t1.Add(-coarseStep); t.After(t1.Add(-searchHorizon)); t = t.Add(-coarseStep) {
		lon, err := s.sunLon(ctx, t, aya)
		if err != nil {
			return nil, err
		}
		sign, _ := anga.SignFromLongitude(lon)
		if sign != sign1 {
			ing, err := s.refineCrossing(ctx, t, lon, nextT, nextLon, sign, sign1, aya)
			if err != nil {
				return nil, err
			}
			if !ing.Time.Before(from) {
				sign1 = sign
				nextT, nextLon = t, lon
				continue
			}
			return ing, nil
		}
		nextT, nextLon = t, lon
	}
	return nil, fmt.Errorf("sankranti: no prior ingress within %v", searchHorizon)
}

func (s *Service) refineCrossing(
	ctx context.Context,
	tLo time.Time, lonLo float64,
	tHi time.Time, _ float64,
	fromSign, intoSign int,
	aya ephemeris.Ayanamsa,
) (*Ingress, error) {
	target := float64(intoSign-1) * 30
	if intoSign == 1 && fromSign == 12 {
		target = 0
	}
	lo, hi := tLo, tHi
	for i := 0; i < 48; i++ {
		mid := lo.Add(hi.Sub(lo) / 2)
		lon, err := s.sunLon(ctx, mid, aya)
		if err != nil {
			return nil, err
		}
		if crossedTarget(lonLo, lon, target) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return newIngress(hi, fromSign, intoSign, target), nil
}

func crossedTarget(start, cur, target float64) bool {
	start = ephemeris.Norm360(start)
	cur = ephemeris.Norm360(cur)
	target = ephemeris.Norm360(target)
	need := ephemeris.Norm360(target - start)
	got := ephemeris.Norm360(cur - start)
	return got+1e-9 >= need
}

func newIngress(tm time.Time, fromSign, intoSign int, lon float64) *Ingress {
	if intoSign < 1 || intoSign > 12 {
		intoSign = ((intoSign-1)%12+12)%12 + 1
	}
	return &Ingress{
		Time:        tm.UTC(),
		IntoSign:    intoSign,
		FromSign:    fromSign,
		Rashi:       rashiEN[intoSign],
		RashiSA:     rashiSA[intoSign],
		NameNP:      monthNP[intoSign],
		NameEN:      monthEN[intoSign],
		PrimaryName: PrimaryName(intoSign),
		CommonNames: CommonNames(intoSign),
		Longitude:   lon,
	}
}

// MakeIngress builds a display-ready ingress from packed cache fields.
func MakeIngress(tm time.Time, fromSign, intoSign int, lon float64) Ingress {
	ing := newIngress(tm, fromSign, intoSign, lon)
	if ing == nil {
		return Ingress{}
	}
	return *ing
}

func (s *Service) sunLon(ctx context.Context, t time.Time, aya ephemeris.Ayanamsa) (float64, error) {
	jd := ephemeris.TimeToJulianDay(t)
	ps, err := s.Eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun})
	if err != nil {
		return 0, err
	}
	if len(ps) == 0 {
		return 0, fmt.Errorf("sankranti: no sun position")
	}
	return ps[0].Longitude, nil
}

// DayInfo builds saura month + sankranti identification for a civil day.
// loc is used for observation-date civil calendar; w must be that day's rise/set.
func (s *Service) DayInfo(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, date time.Time, w DayWindows) (*DayInfo, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("sankranti: nil ephemeris")
	}
	tz := loc.Timezone
	if tz == "" {
		tz = "UTC"
	}
	locTZ, err := domain.LoadLocation(tz)
	if err != nil {
		return nil, err
	}

	var todayIng *Ingress
	y0, m0, d0 := date.In(locTZ).Date()
	dayStart := time.Date(y0, m0, d0, 0, 0, 0, 0, locTZ)
	t := w.PrevSunset.Add(-2 * time.Hour)
	for i := 0; i < 10; i++ {
		ing, err := s.NextIngress(ctx, t, aya)
		if err != nil {
			break
		}
		if ing.Time.After(w.NextSunrise.Add(time.Hour)) {
			break
		}
		if ObservesIngress(ing, dayStart, w) {
			todayIng = ing
			break
		}
		t = ing.Time.Add(time.Minute)
	}

	var monthIng *Ingress
	if todayIng != nil {
		monthIng = todayIng
	} else {
		prev, err := s.PrevIngress(ctx, w.Sunrise.Add(time.Second), aya)
		if err != nil {
			// Stationary / short-range ephemeris: fall back to Sun sign at sunrise.
			return s.dayInfoFromSunriseSign(ctx, aya, w)
		}
		monthIng = prev
	}

	obsDate, err := s.ObservationCivilDate(ctx, loc, aya, monthIng)
	if err != nil {
		y, m, d := monthIng.Time.In(locTZ).Date()
		obsDate = time.Date(y, m, d, 0, 0, 0, 0, locTZ)
	}

	dayNum := int(dayStart.Sub(obsDate).Hours()/24) + 1
	if dayNum < 1 {
		dayNum = 1
	}

	into := monthIng.IntoSign
	sm := SauraMonth{
		Number:         into,
		Rashi:          rashiEN[into],
		RashiSA:        rashiSA[into],
		NameEN:         monthEN[into],
		NameNP:         monthNP[into],
		Day:            dayNum,
		IsSankrantiDay: todayIng != nil,
		Sankranti:      *monthIng,
		Scheme:         schemeNirayanaBS,
	}

	next, err := s.NextIngress(ctx, w.Sunrise.Add(time.Second), aya)
	if err != nil {
		return &DayInfo{SolarMonth: sm}, nil
	}
	if todayIng != nil && almostSameIngress(todayIng, next) {
		next2, err2 := s.NextIngress(ctx, todayIng.Time.Add(time.Minute), aya)
		if err2 == nil {
			next = next2
		}
	}
	return &DayInfo{SolarMonth: sm, NextSankranti: next}, nil
}

func (s *Service) dayInfoFromSunriseSign(ctx context.Context, aya ephemeris.Ayanamsa, w DayWindows) (*DayInfo, error) {
	lon, err := s.sunLon(ctx, w.Sunrise, aya)
	if err != nil {
		return nil, err
	}
	into, _ := anga.SignFromLongitude(lon)
	ing := newIngress(w.Sunrise, into-1, into, float64(into-1)*30)
	if into == 1 {
		ing.FromSign = 12
	}
	sm := SauraMonth{
		Number:         into,
		Rashi:          rashiEN[into],
		RashiSA:        rashiSA[into],
		NameEN:         monthEN[into],
		NameNP:         monthNP[into],
		Day:            1,
		IsSankrantiDay: false,
		Sankranti:      *ing,
		Scheme:         schemeNirayanaBS,
	}
	return &DayInfo{SolarMonth: sm}, nil
}

func almostSameIngress(a, b *Ingress) bool {
	if a == nil || b == nil {
		return false
	}
	return a.IntoSign == b.IntoSign && math.Abs(a.Time.Sub(b.Time).Seconds()) < 120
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
	// After sunset on transit day → next sunrise civil day.
	if local.After(w.Sunset) {
		return dayStart.AddDate(0, 0, 1), nil
	}
	return dayStart, nil
}

// RiseSetWindows computes sunrise/sunset/next sunrise/prev sunset for a civil date.
func (s *Service) RiseSetWindows(ctx context.Context, loc domain.Location, date time.Time) (DayWindows, error) {
	tz := loc.Timezone
	if tz == "" {
		tz = "UTC"
		loc.Timezone = tz
	}
	y, m, d := date.Date()
	dayStart, err := ephemeris.CivilDateStartJD(y, int(m), d, tz)
	if err != nil {
		return DayWindows{}, err
	}
	sunriseJD, err := s.Eph.Sunrise(ctx, loc, dayStart)
	if err != nil {
		return DayWindows{}, err
	}
	sunsetJD, err := s.Eph.Sunset(ctx, loc, sunriseJD)
	if err != nil {
		return DayWindows{}, err
	}
	nextSunriseJD, err := s.Eph.Sunrise(ctx, loc, sunriseJD+domain.JulianDay(0.001))
	if err != nil {
		return DayWindows{}, err
	}
	prevY, prevM, prevD := date.AddDate(0, 0, -1).Date()
	prevStart, err := ephemeris.CivilDateStartJD(prevY, int(prevM), prevD, tz)
	if err != nil {
		return DayWindows{}, err
	}
	prevSunriseJD, err := s.Eph.Sunrise(ctx, loc, prevStart)
	if err != nil {
		return DayWindows{}, err
	}
	prevSunsetJD, err := s.Eph.Sunset(ctx, loc, prevSunriseJD)
	if err != nil {
		return DayWindows{}, err
	}
	return DayWindows{
		Sunrise:     ephemeris.JulianDayToTime(sunriseJD),
		Sunset:      ephemeris.JulianDayToTime(sunsetJD),
		NextSunrise: ephemeris.JulianDayToTime(nextSunriseJD),
		PrevSunset:  ephemeris.JulianDayToTime(prevSunsetJD),
	}, nil
}

// DayInfoForLocation is a convenience that computes rise/set then DayInfo.
func (s *Service) DayInfoForLocation(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, date time.Time) (*DayInfo, error) {
	w, err := s.RiseSetWindows(ctx, loc, date)
	if err != nil {
		return nil, err
	}
	return s.DayInfo(ctx, loc, aya, date, w)
}
