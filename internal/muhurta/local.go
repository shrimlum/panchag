package muhurta

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

// AnnotateLocalClocks sets rounded *_local display fields; exact timestamps stay unchanged.
func AnnotateLocalClocks(res *DailyResult, loc *time.Location) {
	if res == nil || loc == nil {
		return
	}
	res.SunriseLocal = domain.FormatLocalClock12(res.Sunrise, loc)
	res.SunsetLocal = domain.FormatLocalClock12(res.Sunset, loc)
	for i := range res.Core {
		res.Core[i].StartLocal = domain.FormatLocalClock12(res.Core[i].Start, loc)
		res.Core[i].EndLocal = domain.FormatLocalClock12(res.Core[i].End, loc)
	}
	for i := range res.Choghadiya {
		res.Choghadiya[i].StartLocal = domain.FormatLocalClock12(res.Choghadiya[i].Start, loc)
		res.Choghadiya[i].EndLocal = domain.FormatLocalClock12(res.Choghadiya[i].End, loc)
	}
	for i := range res.Hora {
		res.Hora[i].StartLocal = domain.FormatLocalClock12(res.Hora[i].Start, loc)
		res.Hora[i].EndLocal = domain.FormatLocalClock12(res.Hora[i].End, loc)
	}
	for i := range res.Yogas {
		res.Yogas[i].StartLocal = domain.FormatLocalClock12(res.Yogas[i].Start, loc)
		res.Yogas[i].EndLocal = domain.FormatLocalClock12(res.Yogas[i].End, loc)
	}
	for i := range res.UdayaLagna {
		res.UdayaLagna[i].StartLocal = domain.FormatLocalClock12(res.UdayaLagna[i].Start, loc)
		res.UdayaLagna[i].EndLocal = domain.FormatLocalClock12(res.UdayaLagna[i].End, loc)
	}
	for i := range res.PanchakaRahita {
		res.PanchakaRahita[i].StartLocal = domain.FormatLocalClock12(res.PanchakaRahita[i].Start, loc)
		res.PanchakaRahita[i].EndLocal = domain.FormatLocalClock12(res.PanchakaRahita[i].End, loc)
	}
}
