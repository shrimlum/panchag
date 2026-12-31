package electional

import (
	"fmt"
	"slices"
)

// CheckGates returns whether the civil day passes calendar gates for rule.
func CheckGates(rule PurposeRule, snap DaySnapshot, anchor AnchorContext) (bool, []string) {
	var reasons []string

	if len(rule.AllowedLifeDays) > 0 {
		ld := anchor.LifeDayValue()
		if ld == 0 {
			reasons = append(reasons, "birth_date required for life-day gate")
			return false, reasons
		}
		if !slices.Contains(rule.AllowedLifeDays, ld) {
			reasons = append(reasons, fmt.Sprintf("life_day=%d not in allowed %s",
				ld, FormatAllowedLifeDays(rule.AllowedLifeDays)))
			return false, reasons
		}
	}

	if rule.ForbidAdhika && snap.Adhika {
		reasons = append(reasons, "adhika lunar month forbidden")
		return false, reasons
	}
	if rule.ForbidPanchak && snap.Panchak {
		reasons = append(reasons, "panchak day forbidden")
		return false, reasons
	}
	if len(rule.ForbidLunarMonths) > 0 && snap.LunarMonth > 0 {
		if slices.Contains(rule.ForbidLunarMonths, snap.LunarMonth) {
			reasons = append(reasons, fmt.Sprintf("lunar month %d forbidden", snap.LunarMonth))
			return false, reasons
		}
	}
	if len(rule.ForbidTithis) > 0 && snap.Tithi > 0 {
		if slices.Contains(rule.ForbidTithis, snap.Tithi) {
			reasons = append(reasons, fmt.Sprintf("tithi %d forbidden", snap.Tithi))
			return false, reasons
		}
	}
	if rule.ForbidChaturmas && snap.Chaturmas {
		reasons = append(reasons, "chaturmas forbidden")
		return false, reasons
	}
	if rule.ForbidShukraCombust && snap.ShukraCombust {
		reasons = append(reasons, "shukra combust (asta)")
		return false, reasons
	}
	if rule.ForbidGuruCombust && snap.GuruCombust {
		reasons = append(reasons, "guru combust (asta)")
		return false, reasons
	}
	if len(rule.AllowWeekdays) > 0 {
		if !slices.Contains(rule.AllowWeekdays, int(snap.Weekday)) {
			reasons = append(reasons, fmt.Sprintf("weekday %s not allowed", snap.Weekday.String()))
			return false, reasons
		}
	}
	if len(rule.AllowTithis) > 0 && snap.Tithi > 0 {
		if !slices.Contains(rule.AllowTithis, snap.Tithi) {
			reasons = append(reasons, fmt.Sprintf("tithi %d not in allowed set", snap.Tithi))
			return false, reasons
		}
	}
	if len(rule.AllowNakshatras) > 0 && snap.Nakshatra > 0 {
		if !slices.Contains(rule.AllowNakshatras, snap.Nakshatra) {
			reasons = append(reasons, fmt.Sprintf("nakshatra %d not in allowed set", snap.Nakshatra))
			return false, reasons
		}
	}
	if len(rule.ForbidNakshatras) > 0 && snap.Nakshatra > 0 {
		if slices.Contains(rule.ForbidNakshatras, snap.Nakshatra) {
			reasons = append(reasons, fmt.Sprintf("nakshatra %d forbidden", snap.Nakshatra))
			return false, reasons
		}
	}
	if len(rule.ForbidWeekdays) > 0 {
		if slices.Contains(rule.ForbidWeekdays, int(snap.Weekday)) {
			reasons = append(reasons, fmt.Sprintf("weekday %s forbidden", snap.Weekday.String()))
			return false, reasons
		}
	}
	if rule.ForbidPitruPaksha && InPitruPaksha(snap) {
		reasons = append(reasons, "pitru_paksha forbidden")
		return false, reasons
	}
	if rule.ForbidEclipseSutak && snap.EclipseSutak {
		reasons = append(reasons, "eclipse_sutak forbidden")
		return false, reasons
	}
	if rule.ForbidYogaQuality != "" && snap.YogaQuality != "" {
		if snap.YogaQuality == rule.ForbidYogaQuality {
			reasons = append(reasons, fmt.Sprintf("yoga quality %s forbidden", snap.YogaQuality))
			return false, reasons
		}
	}
	if len(rule.ForbidKaranas) > 0 && snap.KaranaName != "" {
		for _, k := range rule.ForbidKaranas {
			if k == snap.KaranaName {
				reasons = append(reasons, fmt.Sprintf("karana %s forbidden", snap.KaranaName))
				return false, reasons
			}
		}
	}
	return true, nil
}

// RuleNeedsGates reports whether panchang data is required before scoring.
func RuleNeedsGates(rule PurposeRule) bool {
	return len(rule.AllowedLifeDays) > 0 ||
		len(rule.ForbidLunarMonths) > 0 ||
		len(rule.ForbidTithis) > 0 ||
		len(rule.AllowWeekdays) > 0 ||
		len(rule.ForbidWeekdays) > 0 ||
		len(rule.AllowTithis) > 0 ||
		len(rule.AllowNakshatras) > 0 ||
		len(rule.ForbidNakshatras) > 0 ||
		rule.ForbidAdhika ||
		rule.ForbidPanchak ||
		rule.ForbidChaturmas ||
		rule.ForbidShukraCombust ||
		rule.ForbidGuruCombust ||
		rule.ForbidPitruPaksha ||
		rule.ForbidEclipseSutak ||
		rule.ForbidYogaQuality != "" ||
		len(rule.ForbidKaranas) > 0
}

// RuleNeedsEclipseSutak reports whether BS-year eclipse prefetch is required.
func RuleNeedsEclipseSutak(rule PurposeRule) bool {
	return rule.ForbidEclipseSutak
}

// RuleNeedsEphemeris reports whether graha positions are needed for gates.
func RuleNeedsEphemeris(rule PurposeRule) bool {
	return rule.ForbidShukraCombust || rule.ForbidGuruCombust
}

// RuleNeedsChaturmasBounds reports whether year chaturmas lookup is needed.
func RuleNeedsChaturmasBounds(rule PurposeRule) bool {
	return rule.ForbidChaturmas
}
