package festival

import "github.com/shrimlum/panchang/internal/anga"

// monthlyLunarDayName qualifies generic Purnima and Amavasya with the amanta
// lunar month. Unknown months keep the catalog display name.
func monthlyLunarDayName(ruleID string, lunarMonth int, adhika bool, fallback string) string {
	var kind string
	switch ruleID {
	case "purnima":
		kind = "Purnima"
	case "amavasya":
		kind = "Amavasya"
	default:
		return fallback
	}
	month := anga.LunarMonthByNumber(lunarMonth, adhika, 0).Name
	if month == "" {
		return fallback
	}
	if adhika {
		return "Adhika " + month + " " + kind
	}
	return month + " " + kind
}
