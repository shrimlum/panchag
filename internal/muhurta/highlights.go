package muhurta

import (
	"strings"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

type HighlightSlot struct {
	Name       string `json:"name"`
	Start      string `json:"start_time"`
	End        string `json:"end_time"`
	StartLocal string `json:"start_local,omitempty"`
	EndLocal   string `json:"end_local,omitempty"`
	Kind       string `json:"kind,omitempty"` // auspicious | avoid
}

// Highlights is a curated subset of daily good/avoid times.
type Highlights struct {
	Auspicious     []HighlightSlot      `json:"auspicious"`
	Avoid          []HighlightSlot      `json:"avoid"`
	ChoghadiyaGood []ChoghadiyaSlot     `json:"choghadiya_good,omitempty"`
	GoodWindows    []RecommendedWindow  `json:"good_windows,omitempty"`
}

// BuildHighlights curates daily muhurta for Layer C UX.
func BuildHighlights(d *DailyResult) Highlights {
	if d == nil {
		return Highlights{}
	}
	var hl Highlights
	for _, w := range d.Core {
		slot := HighlightSlot{
			Name:       w.Name,
			Start:      w.Start.Format(time.RFC3339Nano),
			End:        w.End.Format(time.RFC3339Nano),
			StartLocal: w.StartLocal,
			EndLocal:   w.EndLocal,
		}
		// Sandhya (Pratah / Madhyahna / Sayahna / Ratri) is ritual time, not HighlyFavour.
		if w.HighlyFavour || strings.Contains(w.Name, "Sandhya") {
			slot.Kind = "auspicious"
			hl.Auspicious = append(hl.Auspicious, slot)
		} else if w.Inauspicious {
			slot.Kind = "avoid"
			hl.Avoid = append(hl.Avoid, slot)
		}
	}
	for _, y := range d.Yogas {
		if !y.Auspicious {
			continue
		}
		hl.Auspicious = append(hl.Auspicious, HighlightSlot{
			Name: y.Name, Kind: "auspicious",
			Start: y.Start.Format(time.RFC3339Nano), End: y.End.Format(time.RFC3339Nano),
			StartLocal: y.StartLocal, EndLocal: y.EndLocal,
		})
	}
	for _, c := range d.Choghadiya {
		if c.Kind != ChoghadiyaAmrit && c.Kind != ChoghadiyaShubh && c.Kind != ChoghadiyaLabh {
			continue
		}
		if c.KaalVela || c.VaarVela || c.KaalRatri {
			continue
		}
		hl.ChoghadiyaGood = append(hl.ChoghadiyaGood, c)
	}
	hl.GoodWindows = annotateRecommendedWindows(
		TopRecommendedWindows(d, DefaultDailyRule(), d.Tarabalam, defaultGoodWindowsLimit),
		d.Timezone,
	)
	return hl
}

func annotateRecommendedWindows(wins []RecommendedWindow, tz string) []RecommendedWindow {
	if len(wins) == 0 {
		return nil
	}
	loc, err := loadTZ(tz)
	if err != nil {
		return wins
	}
	out := make([]RecommendedWindow, len(wins))
	for i, w := range wins {
		out[i] = w
		out[i].StartLocal = w.Start.In(loc).Format("15:04")
		out[i].EndLocal = w.End.In(loc).Format("15:04")
	}
	return out
}

func loadTZ(tz string) (*time.Location, error) {
	if tz == "" {
		return time.UTC, nil
	}
	return domain.LoadLocation(tz)
}
