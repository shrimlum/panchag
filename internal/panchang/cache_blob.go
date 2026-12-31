package panchang

const dailyBlobVersion = 2

// DailyBlob is a compact gob representation of DailyResult.
type DailyBlob struct {
	V int

	SunriseMs     int64
	SunsetMs      int64
	NextSunriseMs int64
	MoonriseMs    int64
	MoonsetMs     int64

	TithiN        int
	TithiElong    float64
	TithiElapsed  float64
	TithiEndsMs   int64
	NakN          int
	NakPada       int
	NakEndsMs     int64
	YogaN         int
	YogaEndsMs    int64
	KaranaN       int
	KaranaName    string
	KaranaQuality string
	VaraIdx       int

	LunarN          int
	LunarPurnimanta int
	LunarAdhika     bool

	SolarN            int
	SolarDay          int
	SolarSankrantiDay bool
	SolarIngInto      int
	SolarIngFrom      int
	SolarIngMs        int64
	SolarIngLon       float64

	NextIngInto int
	NextIngMs   int64
	NextIngLon  float64

	Planets  []PlanetBlob
	Muhurtas []TimedFlagBlob
	Yogas    []TimedAuspBlob
	DayFlags []DayFlagBlob
	Karanas  []KaranaPeriodBlob
}

// KaranaPeriodBlob is a karana span without display strings.
type KaranaPeriodBlob struct {
	KaranaN       int
	KaranaName    string
	KaranaQuality string
	StartMs       int64
	EndMs         int64
}

// PlanetBlob is one planet row without display strings.
type PlanetBlob struct {
	Body  uint8
	Sign  uint8
	Lon   float64
	Speed float64
	Retro bool
}

// TimedFlagBlob is a muhurta window without display strings.
type TimedFlagBlob struct {
	Name         string
	StartMs      int64
	EndMs        int64
	Inauspicious bool
	HighlyFavour bool
}

// TimedAuspBlob is a yoga window without display strings.
type TimedAuspBlob struct {
	Name       string
	StartMs    int64
	EndMs      int64
	Auspicious bool
}

// DayFlagBlob is a whole-day flag.
type DayFlagBlob struct {
	Name   string
	Active bool
	Note   string
}

// PackDailyBlob converts a daily result to a compact blob.
func PackDailyBlob(r *DailyResult) DailyBlob {
	if r == nil {
		return DailyBlob{V: dailyBlobVersion}
	}
	b := DailyBlob{
		V:                 dailyBlobVersion,
		SunriseMs:         r.Sunrise.UnixMilli(),
		SunsetMs:          r.Sunset.UnixMilli(),
		NextSunriseMs:     r.NextSunrise.UnixMilli(),
		MoonriseMs:        timePtrMillis(r.Moonrise),
		MoonsetMs:         timePtrMillis(r.Moonset),
		TithiN:            r.Tithi.Number,
		TithiElong:        r.Tithi.Elongation,
		TithiElapsed:      r.Tithi.ElapsedPercent,
		TithiEndsMs:       timePtrMillis(r.Tithi.EndsAt),
		NakN:              r.Nakshatra.Number,
		NakPada:           r.Nakshatra.Pada,
		NakEndsMs:         timePtrMillis(r.Nakshatra.EndsAt),
		YogaN:             r.Yoga.Number,
		YogaEndsMs:        timePtrMillis(r.Yoga.EndsAt),
		KaranaN:           r.Karana.Number,
		KaranaName:        r.Karana.Name,
		KaranaQuality:     r.Karana.Quality,
		VaraIdx:           r.Vara.Index,
		LunarN:            r.LunarMonth.Number,
		LunarPurnimanta:   r.LunarMonth.PurnimantaNumber,
		LunarAdhika:       r.LunarMonth.Adhika,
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
