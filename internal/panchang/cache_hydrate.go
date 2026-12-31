package panchang

import (
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// DailyMeta carries request fields not stored in the blob.
type DailyMeta struct {
	Date     time.Time
	Location domain.Location
	Ayanamsa ephemeris.Ayanamsa
}

// HydrateDailyBlob rebuilds a daily result from blob + request meta.
func HydrateDailyBlob(b DailyBlob, meta DailyMeta) *DailyResult {
	if b.V != dailyBlobVersion {
		return nil
	}
	locTZ, _ := domain.LoadLocation(meta.Location.Timezone)
	if locTZ == nil {
		locTZ = time.UTC
	}
	y, m, d := meta.Date.Date()

	tithi := anga.TithiByNumber(b.TithiN)
	tithi.Elongation = b.TithiElong
	tithi.ElapsedPercent = b.TithiElapsed
	tithi.EndsAt = millisPtr(b.TithiEndsMs)

	nak := anga.NakshatraByNumber(b.NakN)
	nak.Pada = b.NakPada
	nak.EndsAt = millisPtr(b.NakEndsMs)

	yoga := anga.YogaByNumber(b.YogaN)
	yoga.EndsAt = millisPtr(b.YogaEndsMs)

	karana := anga.KaranaByNumber(b.KaranaN, b.KaranaName, b.KaranaQuality)

	sunrise := millisTime(b.SunriseMs)
	sunset := millisTime(b.SunsetMs)
	nextSunrise := millisTime(b.NextSunriseMs)

	solarIng := sankranti.MakeIngress(millisTime(b.SolarIngMs), b.SolarIngFrom, b.SolarIngInto, b.SolarIngLon)
	solar := sankranti.SauraMonth{
		Number:         b.SolarN,
		Rashi:          sankranti.RashiNameEN(b.SolarN),
		RashiSA:        sankranti.RashiNameNE(b.SolarN),
		NameEN:         sankranti.MonthNameEN(b.SolarN),
		NameNP:         sankranti.MonthNameNP(b.SolarN),
		Day:            b.SolarDay,
		IsSankrantiDay: b.SolarSankrantiDay,
		Sankranti:      solarIng,
		Scheme:         "nirayana_bs_saura",
	}

	var nextIng *sankranti.Ingress
	if b.NextIngInto > 0 && b.NextIngMs > 0 {
		ing := sankranti.MakeIngress(millisTime(b.NextIngMs), 0, b.NextIngInto, b.NextIngLon)
		nextIng = &ing
	}

	planets := make([]PlanetView, 0, len(b.Planets))
	for _, p := range b.Planets {
		body := bodyFromID(p.Body)
		sn := int(p.Sign)
		_, sign := anga.SignFromLongitude(p.Lon)
		deg, min, sec := anga.DMS(p.Lon)
		planets = append(planets, PlanetView{
			Name: body, Sign: sign, SignNumber: sn,
			Degrees: deg, Minutes: min, Seconds: sec,
			Longitude: p.Lon, Speed: p.Speed, Retrograde: p.Retro,
		})
	}

	muhurtas := make([]muhurta.Window, 0, len(b.Muhurtas))
	for _, w := range b.Muhurtas {
		start, end := millisTime(w.StartMs), millisTime(w.EndMs)
		muhurtas = append(muhurtas, muhurta.Window{
			Name: w.Name, Start: start, End: end,
			Interval:     domain.Interval{Start: start, End: end},
			Inauspicious: w.Inauspicious, HighlyFavour: w.HighlyFavour,
		})
	}
	yogas := make([]muhurta.YogaWindow, 0, len(b.Yogas))
	for _, y := range b.Yogas {
		start, end := millisTime(y.StartMs), millisTime(y.EndMs)
		yogas = append(yogas, muhurta.YogaWindow{
			Name: y.Name, Start: start, End: end, Auspicious: y.Auspicious,
		})
	}
	flags := make([]muhurta.DayFlag, 0, len(b.DayFlags))
	for _, f := range b.DayFlags {
		flags = append(flags, muhurta.DayFlag{Name: f.Name, Active: f.Active, Note: f.Note})
	}

	karanas := make([]anga.KaranaPeriod, 0, len(b.Karanas))
	for _, k := range b.Karanas {
		start, end := millisTime(k.StartMs), millisTime(k.EndMs)
		karanas = append(karanas, anga.KaranaPeriod{
			Karana: anga.KaranaByNumber(k.KaranaN, k.KaranaName, k.KaranaQuality),
			Start:  start,
			End:    end,
		})
	}

	var moonrise, moonset *time.Time
	if b.MoonriseMs > 0 {
		t := millisTime(b.MoonriseMs)
		moonrise = &t
	}
	if b.MoonsetMs > 0 {
		t := millisTime(b.MoonsetMs)
		moonset = &t
	}

	res := &DailyResult{
		Date:          formatDate(y, m, d),
		Timezone:      meta.Location.Timezone,
		Latitude:      meta.Location.Latitude,
		Longitude:     meta.Location.Longitude,
		Ayanamsa:      meta.Ayanamsa.String(),
		Sunrise:       sunrise,
		Sunset:        sunset,
		NextSunrise:   nextSunrise,
		Moonrise:      moonrise,
		Moonset:       moonset,
		Tithi:         tithi,
		Nakshatra:     nak,
		Yoga:          yoga,
		Karana:        karana,
		Karanas:       karanas,
		Vara:          anga.VaraByIndex(b.VaraIdx),
		LunarMonth:    anga.LunarMonthByNumber(b.LunarN, b.LunarAdhika, b.LunarPurnimanta),
		SolarMonth:    solar,
		NextSankranti: nextIng,
		Planets:       planets,
		Muhurtas:      muhurtas,
		Yogas:         yogas,
		DayFlags:      flags,
	}
	if locTZ != nil {
		res.SunriseLocal = domain.FormatLocalClock12(res.Sunrise, locTZ)
		res.SunsetLocal = domain.FormatLocalClock12(res.Sunset, locTZ)
		if moonrise != nil {
			res.MoonriseLocal = domain.FormatLocalClock12(*moonrise, locTZ)
		}
		if moonset != nil {
			res.MoonsetLocal = domain.FormatLocalClock12(*moonset, locTZ)
		}
		for i := range res.Muhurtas {
			res.Muhurtas[i].StartLocal = domain.FormatLocalClock12(res.Muhurtas[i].Start, locTZ)
			res.Muhurtas[i].EndLocal = domain.FormatLocalClock12(res.Muhurtas[i].End, locTZ)
		}
		for i := range res.Yogas {
			res.Yogas[i].StartLocal = domain.FormatLocalClock12(res.Yogas[i].Start, locTZ)
			res.Yogas[i].EndLocal = domain.FormatLocalClock12(res.Yogas[i].End, locTZ)
		}
		for i := range res.Karanas {
			res.Karanas[i].StartLocal = domain.FormatLocalClock12(res.Karanas[i].Start, locTZ)
			res.Karanas[i].EndLocal = domain.FormatLocalClock12(res.Karanas[i].End, locTZ)
		}
	}
	return res
}
