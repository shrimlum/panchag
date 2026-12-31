package muhurta

import "time"

const dailyBlobVersion = 1

// DailyBlob is a compact gob representation of DailyResult.
type DailyBlob struct {
	V int

	SunriseMs     int64
	SunsetMs      int64
	NextSunriseMs int64

	Core           []windowBlob
	Choghadiya     []choghadiyaBlob
	Hora           []horaBlob
	Yogas          []yogaBlob
	DayFlags       []dayFlagBlob
	UdayaLagna     []lagnaBlob
	PanchakaRahita []panchakaRahitaBlob

	TaraJanma   int
	TaraTransit int
	TaraNum     int
	TaraName    string
	TaraAusp    bool

	ChandraJanma   int
	ChandraTransit int
	ChandraOff     int
	ChandraAusp    bool
	ChandraNote    string
}

type windowBlob struct {
	Name         string
	StartMs      int64
	EndMs        int64
	Inauspicious bool
	HighlyFavour bool
}

type choghadiyaBlob struct {
	Name         string
	Kind         string
	StartMs      int64
	EndMs        int64
	Daytime      bool
	Inauspicious bool
	Auspicious   bool
	VaarVela     bool
	KaalVela     bool
	KaalRatri    bool
}

type horaBlob struct {
	Index   int
	Lord    string
	StartMs int64
	EndMs   int64
	DayHora bool
}

type yogaBlob struct {
	Name       string
	StartMs    int64
	EndMs      int64
	Auspicious bool
}

type dayFlagBlob struct {
	Name   string
	Active bool
	Note   string
}

type lagnaBlob struct {
	Sign    uint8
	StartMs int64
	EndMs   int64
}

type panchakaRahitaBlob struct {
	StartMs int64
	EndMs   int64
	Weekday string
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
	}
	for _, w := range r.Core {
		b.Core = append(b.Core, windowBlob{
			Name: w.Name, StartMs: w.Start.UnixMilli(), EndMs: w.End.UnixMilli(),
			Inauspicious: w.Inauspicious, HighlyFavour: w.HighlyFavour,
		})
	}
	for _, c := range r.Choghadiya {
		b.Choghadiya = append(b.Choghadiya, choghadiyaBlob{
			Name: c.Name, Kind: string(c.Kind),
			StartMs: c.Start.UnixMilli(), EndMs: c.End.UnixMilli(),
			Daytime: c.Daytime, Inauspicious: c.Inauspicious, Auspicious: c.Auspicious,
			VaarVela: c.VaarVela, KaalVela: c.KaalVela, KaalRatri: c.KaalRatri,
		})
	}
	for _, h := range r.Hora {
		b.Hora = append(b.Hora, horaBlob{
			Index: h.Index, Lord: h.Lord,
			StartMs: h.Start.UnixMilli(), EndMs: h.End.UnixMilli(), DayHora: h.DayHora,
		})
	}
	for _, y := range r.Yogas {
		b.Yogas = append(b.Yogas, yogaBlob{
			Name: y.Name, StartMs: y.Start.UnixMilli(), EndMs: y.End.UnixMilli(),
			Auspicious: y.Auspicious,
		})
	}
	for _, f := range r.DayFlags {
		b.DayFlags = append(b.DayFlags, dayFlagBlob(f))
	}
	for _, l := range r.UdayaLagna {
		b.UdayaLagna = append(b.UdayaLagna, lagnaBlob{
			Sign: uint8(l.SignNumber), StartMs: l.Start.UnixMilli(), EndMs: l.End.UnixMilli(),
		})
	}
	for _, p := range r.PanchakaRahita {
		b.PanchakaRahita = append(b.PanchakaRahita, panchakaRahitaBlob{
			StartMs: p.Start.UnixMilli(), EndMs: p.End.UnixMilli(), Weekday: p.Weekday,
		})
	}
	if r.Tarabalam != nil {
		b.TaraJanma = r.Tarabalam.JanmaNakshatra
		b.TaraTransit = r.Tarabalam.TransitNakshatra
		b.TaraNum = r.Tarabalam.Number
		b.TaraName = r.Tarabalam.Name
		b.TaraAusp = r.Tarabalam.Auspicious
	}
	if r.Chandrabalam != nil {
		b.ChandraJanma = r.Chandrabalam.JanmaRashi
		b.ChandraTransit = r.Chandrabalam.TransitRashi
		b.ChandraOff = r.Chandrabalam.Offset
		b.ChandraAusp = r.Chandrabalam.Auspicious
		b.ChandraNote = r.Chandrabalam.Note
	}
	return b
}

func formatCivilDate(y int, m time.Month, d int) string {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}
