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

	// Count civil dates, not elapsed hours: DST days are 23 or 25 hours long.
	oy, om, od := obsDate.Date()
	today := time.Date(y0, m0, d0, 0, 0, 0, 0, time.UTC)
	observed := time.Date(oy, om, od, 0, 0, 0, 0, time.UTC)
	dayNum := int(today.Sub(observed)/(24*time.Hour)) + 1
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

// DayInfoForLocation is a convenience that computes rise/set then DayInfo.
func (s *Service) DayInfoForLocation(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, date time.Time) (*DayInfo, error) {
	w, err := s.RiseSetWindows(ctx, loc, date)
	if err != nil {
		return nil, err
	}
	return s.DayInfo(ctx, loc, aya, date, w)
}
