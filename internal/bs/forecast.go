package bs

import (
	"fmt"
	"strconv"
)

const SchemeForecast = "nepali_civil_forecast" // astro + applied adjustments

// ForecastCalendar builds a calendar for years that lack civil tables by applying
// the adjustment book to an astronomical (generated) calendar.
// Years already present in civil are copied unchanged (pinned truth).
// Forecast years are marked with SchemeForecast on the returned calendar.
func ForecastCalendar(astro, civil *Calendar, book *AdjustmentBook) (*Calendar, error) {
	if astro == nil {
		return nil, fmt.Errorf("bs: nil astro calendar")
	}
	applied, err := ApplyAdjustments(astro, book)
	if err != nil {
		return nil, err
	}
	out := &Calendar{
		Scheme:      SchemeForecast,
		Description: "Civil tables where available; otherwise astro + learned civil−astro adjustments (forecast)",
		Location:    astro.Location,
		Ayanamsa:    astro.Ayanamsa,
		EpochAD:     astro.EpochAD,
		EpochBSYear: astro.EpochBSYear,
		Years:       map[string][]int{},
	}
	if civil != nil {
		if civil.EpochAD != "" {
			out.EpochAD = civil.EpochAD
		}
		if civil.EpochBSYear != 0 {
			out.EpochBSYear = civil.EpochBSYear
		}
		for y, months := range civil.Years {
			cp := make([]int, len(months))
			copy(cp, months)
			out.Years[y] = cp
		}
	}
	for y, months := range applied.Years {
		if _, pinned := out.Years[y]; pinned {
			continue
		}
		if len(months) != 12 {
			continue
		}
		cp := make([]int, 12)
		copy(cp, months)
		out.Years[y] = cp
	}
	if len(out.Years) == 0 {
		return nil, fmt.Errorf("bs: forecast produced no years")
	}
	return out, nil
}

// YearSource reports whether a BS year is pinned civil or forecast in cal.
func YearSource(cal *Calendar, civil *Calendar, year int) string {
	if cal == nil {
		return ""
	}
	key := strconv.Itoa(year)
	if civil != nil {
		if _, ok := civil.Years[key]; ok {
			return SchemeCivil
		}
	}
	if _, ok := cal.Years[key]; ok {
		if cal.Scheme == SchemeForecast {
			return SchemeForecast
		}
		return cal.Scheme
	}
	return ""
}
