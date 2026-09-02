package panchang

import (
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
)

const dailyBlobVersion = 2

// DailyBlob is a compact msgpack representation of DailyResult.
type DailyBlob struct {
	V int `msgpack:"v"`

	SunriseMs     int64 `msgpack:"sr"`
	SunsetMs      int64 `msgpack:"ss"`
	NextSunriseMs int64 `msgpack:"nsr"`
	MoonriseMs    int64 `msgpack:"mr"`
	MoonsetMs     int64 `msgpack:"ms"`

	TithiN        int     `msgpack:"tn"`
	TithiElong    float64 `msgpack:"te"`
	TithiElapsed  float64 `msgpack:"tp"`
	TithiEndsMs   int64   `msgpack:"tend"`
	NakN          int     `msgpack:"nn"`
	NakPada       int     `msgpack:"np"`
	NakEndsMs     int64   `msgpack:"nend"`
	YogaN         int     `msgpack:"yn"`
	YogaEndsMs    int64   `msgpack:"yend"`
	KaranaN       int     `msgpack:"kn"`
	KaranaName    string  `msgpack:"knm,omitempty"`
	KaranaQuality string  `msgpack:"kq,omitempty"`
	VaraIdx       int     `msgpack:"vi"`

	LunarN          int  `msgpack:"lm"`
	LunarPurnimanta int  `msgpack:"lp"`
	LunarAdhika     bool `msgpack:"la"`

	SolarN            int   `msgpack:"sm"`
	SolarDay          int   `msgpack:"sd"`
	SolarSankrantiDay bool  `msgpack:"ssd"`
	SolarIngInto      int   `msgpack:"sii"`
	SolarIngFrom      int   `msgpack:"sif"`
	SolarIngMs        int64 `msgpack:"sim"`
	SolarIngLon       float64 `msgpack:"sil"`

	NextIngInto int     `msgpack:"nii"`
	NextIngMs   int64   `msgpack:"nim"`
	NextIngLon  float64 `msgpack:"nil"`

	Planets  []PlanetBlob      `msgpack:"pl"`
	Muhurtas []TimedFlagBlob   `msgpack:"mu"`
	Yogas    []TimedAuspBlob   `msgpack:"yo"`
	DayFlags []DayFlagBlob     `msgpack:"df"`
	Karanas  []KaranaPeriodBlob `msgpack:"ka"`
}

// KaranaPeriodBlob is a karana span without display strings.
type KaranaPeriodBlob struct {
	KaranaN       int    `msgpack:"kn"`
	KaranaName    string `msgpack:"knm,omitempty"`
	KaranaQuality string `msgpack:"kq,omitempty"`
	StartMs       int64  `msgpack:"st"`
	EndMs         int64  `msgpack:"en"`
}

// PlanetBlob is one planet row without display strings.
type PlanetBlob struct {
	Body   uint8   `msgpack:"b"`
	Sign   uint8   `msgpack:"s"`
	Lon    float64 `msgpack:"l"`
	Speed  float64 `msgpack:"sp"`
	Retro  bool    `msgpack:"r"`
}

// TimedFlagBlob is a muhurta window without display strings.
type TimedFlagBlob struct {
	Name         string `msgpack:"n"`
	StartMs      int64  `msgpack:"st"`
	EndMs        int64  `msgpack:"en"`
	Inauspicious bool   `msgpack:"i"`
	HighlyFavour bool   `msgpack:"f"`
}

// TimedAuspBlob is a yoga window without display strings.
type TimedAuspBlob struct {
	Name       string `msgpack:"n"`
	StartMs    int64  `msgpack:"st"`
	EndMs      int64  `msgpack:"en"`
	Auspicious bool   `msgpack:"a"`
}

// DayFlagBlob is a whole-day flag.
type DayFlagBlob struct {
	Name   string `msgpack:"n"`
	Active bool   `msgpack:"a"`
	Note   string `msgpack:"no,omitempty"`
}

// PackDailyBlob converts a daily result to a compact blob.
func PackDailyBlob(r *DailyResult) DailyBlob {
	if r == nil {
		return DailyBlob{V: dailyBlobVersion}
	}
	b := DailyBlob{
		V:             dailyBlobVersion,
		SunriseMs:     r.Sunrise.UnixMilli(),
		SunsetMs:      r.Sunset.UnixMilli(),
		NextSunriseMs: r.NextSunrise.UnixMilli(),
		MoonriseMs:    timePtrMillis(r.Moonrise),
		MoonsetMs:     timePtrMillis(r.Moonset),
		TithiN:        r.Tithi.Number,
		TithiElong:    r.Tithi.Elongation,
		TithiElapsed:  r.Tithi.ElapsedPercent,
		TithiEndsMs:   timePtrMillis(r.Tithi.EndsAt),
		NakN:          r.Nakshatra.Number,
		NakPada:       r.Nakshatra.Pada,
		NakEndsMs:     timePtrMillis(r.Nakshatra.EndsAt),
		YogaN:         r.Yoga.Number,
		YogaEndsMs:    timePtrMillis(r.Yoga.EndsAt),
		KaranaN:       r.Karana.Number,
		KaranaName:    r.Karana.Name,
		KaranaQuality: r.Karana.Quality,
		VaraIdx:       r.Vara.Index,
		LunarN:          r.LunarMonth.Number,
		LunarPurnimanta: r.LunarMonth.PurnimantaNumber,
		LunarAdhika:     r.LunarMonth.Adhika,
		SolarN:            r.SolarMonth.Number,
		SolarDay:          r.SolarMonth.Day,
		SolarSankrantiDay: r.SolarMonth.IsSankrantiDay,
		SolarIngInto:      r.SolarMonth.Sankranti.IntoSign,
		SolarIngFrom:      r.SolarMonth.Sankranti.FromSign,
		SolarIngMs:        r.SolarMonth.Sankranti.Time.UnixMilli(),
		SolarIngLon:       r.SolarMonth.Sankranti.Longitude,
	}
	if r.NextSankranti != nil {
		b.NextIngInto = r.NextSankranti.IntoSign
		b.NextIngMs = r.NextSankranti.Time.UnixMilli()
		b.NextIngLon = r.NextSankranti.Longitude
	}
	for _, p := range r.Planets {
		b.Planets = append(b.Planets, PlanetBlob{
			Body:  bodyID(p.Name),
			Sign:  uint8(p.SignNumber),
			Lon:   p.Longitude,
			Speed: p.Speed,
			Retro: p.Retrograde,
		})
	}
	for _, w := range r.Muhurtas {
		b.Muhurtas = append(b.Muhurtas, TimedFlagBlob{
			Name: w.Name, StartMs: w.Start.UnixMilli(), EndMs: w.End.UnixMilli(),
			Inauspicious: w.Inauspicious, HighlyFavour: w.HighlyFavour,
		})
	}
	for _, y := range r.Yogas {
		b.Yogas = append(b.Yogas, TimedAuspBlob{
			Name: y.Name, StartMs: y.Start.UnixMilli(), EndMs: y.End.UnixMilli(),
			Auspicious: y.Auspicious,
		})
	}
	for _, f := range r.DayFlags {
		b.DayFlags = append(b.DayFlags, DayFlagBlob{Name: f.Name, Active: f.Active, Note: f.Note})
	}
	for _, k := range r.Karanas {
		b.Karanas = append(b.Karanas, KaranaPeriodBlob{
			KaranaN: k.Number, KaranaName: k.Name, KaranaQuality: k.Quality,
			StartMs: k.Start.UnixMilli(), EndMs: k.End.UnixMilli(),
		})
	}
	return b
}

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

func bodyID(name string) uint8 {
	switch name {
	case "Sun":
		return 1
	case "Moon":
		return 2
	case "Mars":
		return 3
	case "Mercury":
		return 4
	case "Jupiter":
		return 5
	case "Venus":
		return 6
	case "Saturn":
		return 7
	case "Rahu":
		return 8
	case "Ketu":
		return 9
	default:
		return 0
	}
}

func bodyFromID(id uint8) string {
	switch id {
	case 1:
		return "Sun"
	case 2:
		return "Moon"
	case 3:
		return "Mars"
	case 4:
		return "Mercury"
	case 5:
		return "Jupiter"
	case 6:
		return "Venus"
	case 7:
		return "Saturn"
	case 8:
		return "Rahu"
	case 9:
		return "Ketu"
	default:
		return "Unknown"
	}
}

func timePtrMillis(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.UnixMilli()
}

func millisPtr(ms int64) *time.Time {
	if ms == 0 {
		return nil
	}
	t := time.UnixMilli(ms).UTC()
	return &t
}

func millisTime(ms int64) time.Time {
	return time.UnixMilli(ms).UTC()
}

func formatDate(y int, m time.Month, d int) string {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}
