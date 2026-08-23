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
	return true, nil
}

// RuleNeedsGates reports whether panchang data is required before scoring.
func RuleNeedsGates(rule PurposeRule) bool {
	return len(rule.AllowedLifeDays) > 0 ||
		len(rule.ForbidLunarMonths) > 0 ||
		len(rule.ForbidTithis) > 0 ||
		rule.ForbidAdhika ||
		rule.ForbidPanchak
}
