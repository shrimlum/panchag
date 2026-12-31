package festival

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

// Service matches festivals using daily panchang angas.
type Service struct {
	Rules    *Collection
	Panchang panchang.Backend
}

// DayRequest asks for festivals on one civil date.
type DayRequest struct {
	Location domain.Location
	Date     time.Time
	Ayanamsa ephemeris.Ayanamsa
}

// DayResult is the festival list for a date.
type DayResult struct {
	Date      string  `json:"date"`
	Timezone  string  `json:"timezone"`
	Festivals []Match `json:"festivals"`
}

// Day computes festivals for a single civil date at location.
func (s *Service) Day(ctx context.Context, req DayRequest) (*DayResult, error) {
	if s.Panchang == nil || s.Rules == nil {
		return nil, fmt.Errorf("festival: missing panchang or rules")
	}
	dayCtx, err := s.dayContext(ctx, req.Location, req.Date, req.Ayanamsa)
	if err != nil {
		return nil, err
	}
	prevCtx, prevErr := s.dayContext(ctx, req.Location, req.Date.AddDate(0, 0, -1), req.Ayanamsa)
	nextCtx, nextErr := s.dayContext(ctx, req.Location, req.Date.AddDate(0, 0, 1), req.Ayanamsa)
	static := prevErr == nil && nextErr == nil &&
		sameDayAngas(prevCtx.Sunrise, dayCtx.Sunrise) &&
		sameDayAngas(nextCtx.Sunrise, dayCtx.Sunrise)
	if prevErr == nil {
		dayCtx.PrevArunodaya = prevCtx.Arunodaya
		dayCtx.PrevNishita = prevCtx.Nishita
		dayCtx.PrevNishitaStart = prevCtx.NishitaStart
		dayCtx.PrevPradosh = prevCtx.Pradosh
		dayCtx.PrevMadhyahna = prevCtx.Madhyahna
		dayCtx.PrevAparahna = prevCtx.Aparahna
		dayCtx.PrevAfterSunrise = prevCtx.AfterSunrise
		dayCtx.PrevAfterSunriseShort = prevCtx.AfterSunriseShort
		if !static {
			dayCtx.PrevSunrise = prevCtx.Sunrise
		}
	}
	if nextErr == nil {
		dayCtx.NextSunrise = nextCtx.Sunrise
		dayCtx.NextNishita = nextCtx.Nishita
		dayCtx.NextNishitaStart = nextCtx.NishitaStart
		dayCtx.NextPradosh = nextCtx.Pradosh
		dayCtx.NextMadhyahna = nextCtx.Madhyahna
		dayCtx.NextAparahna = nextCtx.Aparahna
		dayCtx.NextAfterSunrise = nextCtx.AfterSunrise
		dayCtx.NextAfterSunriseShort = nextCtx.AfterSunriseShort
		if !static {
			dayCtx.NextArunodaya = nextCtx.Arunodaya
		}
	}
	// Resolve Holika across prev/today/next so carry-forward and vriddhi collapse work.
	{
		var stretch []DayContext
		todayIdx := 0
		if prevErr == nil {
			stretch = append(stretch, prevCtx)
			todayIdx = 1
		}
		stretch = append(stretch, dayCtx)
		if nextErr == nil {
			stretch = append(stretch, nextCtx)
		}
		resolveHolikaNeighbors(stretch)
		dayCtx = stretch[todayIdx]
	}
	if !static {
		ahead := []int{dayCtx.Sunrise.TithiNumber}
		for off := 1; off <= 8; off++ {
			nc, err := s.dayContext(ctx, req.Location, req.Date.AddDate(0, 0, off), req.Ayanamsa)
			if err != nil || nc.Sunrise.TithiNumber == 0 {
				break
			}
			ahead = append(ahead, nc.Sunrise.TithiNumber)
		}
		dayCtx.UpcomingSunriseTithis = ahead
	}
	festivals := s.Rules.MatchDayContext(dayCtx)
	seen := map[string]bool{}
	for _, m := range festivals {
		seen[m.ID] = true
	}
	for _, r := range s.Rules.Rules {
		if r.Timing.AnchorFestivalID == "" {
			continue
		}
		srcDate := req.Date.AddDate(0, 0, -r.Timing.Offset)
		srcCtx, err := s.dayContext(ctx, req.Location, srcDate, req.Ayanamsa)
		if err != nil {
			return nil, err
		}
		anchorHit := false
		for _, m := range s.Rules.MatchDayContext(srcCtx) {
			if m.ID == r.Timing.AnchorFestivalID {
				anchorHit = true
				break
			}
		}
		if !anchorHit || seen[r.ID] {
			continue
		}
		festivals = append(festivals, Match{
			ID:       r.ID,
			Name:     r.DisplayName(),
			Tags:     append([]string(nil), r.Tags...),
			Anga:     "relative",
			Priority: r.Timing.Priority,
		})
		seen[r.ID] = true
	}
	festivals = FilterByLocation(festivals, req.Location)
	y, m, d := req.Date.Date()
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	return &DayResult{
		Date:      fmt.Sprintf("%04d-%02d-%02d", y, m, d),
		Timezone:  tz,
		Festivals: festivals,
	}, nil
}
