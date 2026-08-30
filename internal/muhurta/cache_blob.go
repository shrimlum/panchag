package muhurta

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

const dailyBlobVersion = 1

// DailyBlob is a compact msgpack representation of DailyResult.
type DailyBlob struct {
	V int `msgpack:"v"`

	SunriseMs     int64 `msgpack:"sr"`
	SunsetMs      int64 `msgpack:"ss"`
	NextSunriseMs int64 `msgpack:"nsr"`

	Core           []windowBlob          `msgpack:"co"`
	Choghadiya     []choghadiyaBlob      `msgpack:"ch"`
	Hora           []horaBlob            `msgpack:"ho"`
	Yogas          []yogaBlob            `msgpack:"yo"`
	DayFlags       []dayFlagBlob         `msgpack:"df"`
	UdayaLagna     []lagnaBlob           `msgpack:"ul"`
	PanchakaRahita []panchakaRahitaBlob  `msgpack:"pr"`

	TaraJanma   int    `msgpack:"tj"`
	TaraTransit int    `msgpack:"tt"`
	TaraNum     int    `msgpack:"tn"`
	TaraName    string `msgpack:"tna,omitempty"`
	TaraAusp    bool   `msgpack:"ta"`

	ChandraJanma   int    `msgpack:"cj"`
	ChandraTransit int    `msgpack:"ct"`
	ChandraOff     int    `msgpack:"co2"`
	ChandraAusp    bool   `msgpack:"ca"`
	ChandraNote    string `msgpack:"cn,omitempty"`
}

type windowBlob struct {
	Name         string `msgpack:"n"`
	StartMs      int64  `msgpack:"st"`
	EndMs        int64  `msgpack:"en"`
	Inauspicious bool   `msgpack:"i"`
	HighlyFavour bool   `msgpack:"f"`
}

type choghadiyaBlob struct {
	Name         string `msgpack:"n"`
	Kind         string `msgpack:"k"`
	StartMs      int64  `msgpack:"st"`
	EndMs        int64  `msgpack:"en"`
	Daytime      bool   `msgpack:"d"`
	Inauspicious bool   `msgpack:"i"`
	Auspicious   bool   `msgpack:"a"`
	VaarVela     bool   `msgpack:"vv"`
	KaalVela     bool   `msgpack:"kv"`
	KaalRatri    bool   `msgpack:"kr"`
}

type horaBlob struct {
	Index   int    `msgpack:"i"`
	Lord    string `msgpack:"l"`
	StartMs int64  `msgpack:"st"`
	EndMs   int64  `msgpack:"en"`
	DayHora bool   `msgpack:"d"`
}

type yogaBlob struct {
	Name       string `msgpack:"n"`
	StartMs    int64  `msgpack:"st"`
	EndMs      int64  `msgpack:"en"`
	Auspicious bool   `msgpack:"a"`
}

type dayFlagBlob struct {
	Name   string `msgpack:"n"`
	Active bool   `msgpack:"a"`
	Note   string `msgpack:"no,omitempty"`
}

type lagnaBlob struct {
	Sign    uint8 `msgpack:"s"`
	StartMs int64 `msgpack:"st"`
	EndMs   int64 `msgpack:"en"`
}

type panchakaRahitaBlob struct {
	StartMs int64  `msgpack:"st"`
	EndMs   int64  `msgpack:"en"`
	Weekday string `msgpack:"w,omitempty"`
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
		b.DayFlags = append(b.DayFlags, dayFlagBlob{Name: f.Name, Active: f.Active, Note: f.Note})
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

	res := &DailyResult{
		Date:        formatCivilDate(y, m, d),
		Timezone:    meta.Location.Timezone,
		Sunrise:     millisTime(b.SunriseMs),
		Sunset:      millisTime(b.SunsetMs),
		NextSunrise: millisTime(b.NextSunriseMs),
	}
	for _, w := range b.Core {
		start, end := millisTime(w.StartMs), millisTime(w.EndMs)
		res.Core = append(res.Core, Window{
			Name: w.Name, Start: start, End: end,
			Interval: domain.Interval{Start: start, End: end},
			Inauspicious: w.Inauspicious, HighlyFavour: w.HighlyFavour,
		})
	}
	for _, c := range b.Choghadiya {
		start, end := millisTime(c.StartMs), millisTime(c.EndMs)
		res.Choghadiya = append(res.Choghadiya, ChoghadiyaSlot{
			Name: c.Name, Kind: ChoghadiyaKind(c.Kind),
			Start: start, End: end,
			Daytime: c.Daytime, Inauspicious: c.Inauspicious, Auspicious: c.Auspicious,
			VaarVela: c.VaarVela, KaalVela: c.KaalVela, KaalRatri: c.KaalRatri,
		})
	}
	for _, h := range b.Hora {
		start, end := millisTime(h.StartMs), millisTime(h.EndMs)
		res.Hora = append(res.Hora, HoraSlot{
			Index: h.Index, Lord: h.Lord, Start: start, End: end, DayHora: h.DayHora,
		})
	}
	for _, y := range b.Yogas {
		start, end := millisTime(y.StartMs), millisTime(y.EndMs)
		res.Yogas = append(res.Yogas, YogaWindow{
			Name: y.Name, Start: start, End: end, Auspicious: y.Auspicious,
		})
	}
	for _, f := range b.DayFlags {
		res.DayFlags = append(res.DayFlags, DayFlag{Name: f.Name, Active: f.Active, Note: f.Note})
	}
	var signLords = [12]string{
		"Mars", "Venus", "Mercury", "Moon", "Sun", "Mercury",
		"Venus", "Mars", "Jupiter", "Saturn", "Saturn", "Jupiter",
	}
	var signNames = [12]string{
		"Mesha", "Vrishabha", "Mithuna", "Karka", "Simha", "Kanya",
		"Tula", "Vrischika", "Dhanu", "Makara", "Kumbha", "Meena",
	}
	for _, l := range b.UdayaLagna {
		sn := int(l.Sign)
		if sn < 1 || sn > 12 {
			continue
		}
		start, end := millisTime(l.StartMs), millisTime(l.EndMs)
		res.UdayaLagna = append(res.UdayaLagna, LagnaWindow{
			Sign: signNames[sn-1], SignNumber: sn, Lord: signLords[sn-1],
			Start: start, End: end,
		})
	}
	for _, p := range b.PanchakaRahita {
		start, end := millisTime(p.StartMs), millisTime(p.EndMs)
		res.PanchakaRahita = append(res.PanchakaRahita, PanchakaRahitaWindow{
			Start: start, End: end, Weekday: p.Weekday,
		})
	}
	if b.TaraJanma > 0 {
		res.Tarabalam = &TaraResult{
			JanmaNakshatra: b.TaraJanma, TransitNakshatra: b.TaraTransit,
			Number: b.TaraNum, Name: b.TaraName, Auspicious: b.TaraAusp,
		}
	}
	if b.ChandraJanma > 0 {
		res.Chandrabalam = &ChandraBalamResult{
			JanmaRashi: b.ChandraJanma, TransitRashi: b.ChandraTransit,
			Offset: b.ChandraOff, Auspicious: b.ChandraAusp, Note: b.ChandraNote,
		}
	}
	AnnotateLocalClocks(res, locTZ)
	res.Highlights = BuildHighlights(res)
	return res
}

func millisTime(ms int64) time.Time {
	return time.UnixMilli(ms).UTC()
}

func formatCivilDate(y int, m time.Month, d int) string {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}
