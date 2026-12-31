package festival

import "strings"

func isVaishnavaPriority(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "vaishnava", "vaisnava":
		return true
	default:
		return false
	}
}

func isHolikaDrikPriority(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "holika_drik", "drik_holika":
		return true
	default:
		return false
	}
}

func (c *Collection) matchHolikaDrik(r Rule, ctx DayContext) (Match, bool) {
	if !ctx.HolikaObserves {
		return Match{}, false
	}
	if strings.ToLower(r.Timing.AngaType) != "tithi" || r.Timing.AngaNumber != 15 {
		return Match{}, false
	}
	return Match{
		ID:       r.ID,
		Name:     r.DisplayName(),
		Tags:     append([]string(nil), r.Tags...),
		Anga:     "tithi",
		Priority: r.Timing.Priority,
	}, true
}

func isPuurvaviddha(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", "puurvaviddha", "purvaviddha":
		return true
	default:
		return false
	}
}

func isUttaraviddha(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "uttaraviddha", "uttara", "paraviddha", "para":
		return true
	default:
		return false
	}
}
