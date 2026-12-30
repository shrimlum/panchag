package festival

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ekadashi"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/vaishnava"
)

func (s *Service) dayContext(ctx context.Context, loc domain.Location, date time.Time, aya ephemeris.Ayanamsa) (DayContext, error) {
	daily, err := s.Panchang.Daily(ctx, panchang.DailyRequest{
		Location: loc, Date: date, Ayanamsa: aya,
	})
	if err != nil {
		return DayContext{}, err
	}
	return s.contextFromDaily(ctx, loc, aya, daily)
}

func (s *Service) contextFromDaily(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, daily *panchang.DailyResult) (DayContext, error) {
	solar := daily.SolarMonth.Number
	if solar == 0 {
		for _, p := range daily.Planets {
			if p.Name == "Sun" {
				solar = p.SignNumber
				break
			}
		}
	}
	sunrise := FromPanchang(daily.Tithi, daily.Nakshatra, daily.Yoga, daily.Vara, daily.LunarMonth, solar)
	if daily.SolarMonth.IsSankrantiDay {
		sunrise.SankrantiInto = daily.SolarMonth.Sankranti.IntoSign
	}

	stamp := func(na DayAngas) DayAngas {
		na.LunarMonth = sunrise.LunarMonth
		na.SolarMonth = sunrise.SolarMonth
		na.WeekdayIndex = sunrise.WeekdayIndex
		na.SankrantiInto = sunrise.SankrantiInto
		na.Adhika = sunrise.Adhika
		return na
	}

	nishitaAngas := sunrise
	nishitaStartAngas := sunrise
	if nish, ok := muhurta.Nishita(daily.Sunset, daily.NextSunrise); ok {
		mid := nish.Start.Add(nish.End.Sub(nish.Start) / 2)
		if na, err := s.angasAt(ctx, aya, mid); err == nil {
			nishitaAngas = stamp(na)
		}
		// Nishita start: catch Ashtami that expires before midpoint (Janmashtami).
		if na, err := s.angasAt(ctx, aya, nish.Start); err == nil {
			nishitaStartAngas = stamp(na)
		}
	}

	arunodayaAngas := sunrise
	arun := vaishnava.ArunodayaInstant(daily.Sunrise)
	if na, err := s.angasAt(ctx, aya, arun); err == nil {
		arunodayaAngas = stamp(na)
	}

	pradoshAngas := sunrise
	pradoshT := daily.Sunset.Add(12 * time.Minute)
	if na, err := s.angasAt(ctx, aya, pradoshT); err == nil {
		pradoshAngas = stamp(na)
	}

	madhyahnaAngas := sunrise
	if daily.Sunset.After(daily.Sunrise) {
		mid := daily.Sunrise.Add(daily.Sunset.Sub(daily.Sunrise) / 2)
		if na, err := s.angasAt(ctx, aya, mid); err == nil {
			madhyahnaAngas = stamp(na)
		}
	}

	aparahnaAngas := sunrise
	if parts := muhurta.DayParts(daily.Sunrise, daily.Sunset, 5); len(parts) == 5 {
		mid := parts[3].Start.Add(parts[3].End.Sub(parts[3].Start) / 2)
		if na, err := s.angasAt(ctx, aya, mid); err == nil {
			aparahnaAngas = stamp(na)
		}
	}

	afterSunrise := sunrise
	if na, err := s.angasAt(ctx, aya, daily.Sunrise.Add(ekadashi.AlpaWindow)); err == nil {
		afterSunrise = stamp(na)
	}
	afterSunriseShort := sunrise
	if na, err := s.angasAt(ctx, aya, daily.Sunrise.Add(ekadashi.AlpaShortWindow)); err == nil {
		afterSunriseShort = stamp(na)
	}

	holikaObs, holikaReason := s.evalHolika(ctx, aya, daily, pradoshAngas, pradoshT)

	return DayContext{
		Sunrise:           sunrise,
		Nishita:           nishitaAngas,
		NishitaStart:      nishitaStartAngas,
		Arunodaya:         arunodayaAngas,
		Pradosh:           pradoshAngas,
		Madhyahna:         madhyahnaAngas,
		Aparahna:          aparahnaAngas,
		AfterSunrise:      afterSunrise,
		AfterSunriseShort: afterSunriseShort,
		HolikaObserves:    holikaObs,
		HolikaReason:      holikaReason,
	}, nil
}

func (s *Service) angasAt(ctx context.Context, aya ephemeris.Ayanamsa, t time.Time) (DayAngas, error) {
	jd := ephemeris.TimeToJulianDay(t.UTC())
	pos, err := s.Panchang.Ephemeris().Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
	if err != nil {
		return DayAngas{}, err
	}
	var sun, moon float64
	for _, p := range pos {
		switch p.Body {
		case ephemeris.Sun:
			sun = p.Longitude
		case ephemeris.Moon:
			moon = p.Longitude
		}
	}
	ti, n, y, _ := anga.FromLongitudes(sun, moon)
	return DayAngas{
		TithiNumber:     ti.Number,
		NakshatraNumber: n.Number,
		YogaNumber:      y.Number,
		SolarMonth:      SolarMonthFromSun(sun),
	}, nil
}

func sameDayAngas(a, b DayAngas) bool {
	return a.TithiNumber == b.TithiNumber &&
		a.NakshatraNumber == b.NakshatraNumber &&
		a.YogaNumber == b.YogaNumber &&
		a.LunarMonth == b.LunarMonth &&
		a.Adhika == b.Adhika
}

// relativePad returns days to extend a month calendar so relative offsets resolve.
func relativePad(c *Collection) int {
	pad := 7
	if c == nil {
		return pad
	}
	for _, r := range c.Rules {
		if r.Timing.AnchorFestivalID == "" {
			continue
		}
		o := r.Timing.Offset
		if o < 0 {
			o = -o
		}
		if o+1 > pad {
			pad = o + 1
		}
	}
	return pad
}
