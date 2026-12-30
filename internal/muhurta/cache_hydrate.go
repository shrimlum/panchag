package muhurta

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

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
			Interval:     domain.Interval{Start: start, End: end},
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
		res.DayFlags = append(res.DayFlags, DayFlag(f))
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
