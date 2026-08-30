package electional

import (
	"github.com/shrimlum/panchang/internal/muhurta"
)

// ScoredWindow is one recommended interval with reasons.
type ScoredWindow = muhurta.RecommendedWindow

// WindowRuleFromPurpose maps a purpose rule to window scoring config.
func WindowRuleFromPurpose(rule PurposeRule) muhurta.WindowRule {
	return muhurta.WindowRule{
		PreferChoghadiya:   rule.PreferChoghadiya,
		ForbidCore:         rule.ForbidCore,
		ForbidVela:         rule.ForbidVela,
		ForbidGandaMool:    rule.ForbidGandaMool,
		ForbidVinchudo:     rule.ForbidVinchudo,
		RequirePanchakaRah: rule.RequirePanchakaRah,
		BoostWindows:       rule.BoostWindows,
		PreferHoraLords:    rule.PreferHoraLords,
		PreferLagnaSigns:   rule.PreferLagnaSigns,
		RequireAuspTara:    rule.RequireAuspTara,
	}
}

// ScoreDay ranks auspicious windows for a purpose against one DailyResult.
func ScoreDay(day *muhurta.DailyResult, rule PurposeRule, tara *muhurta.TaraResult) []ScoredWindow {
	return muhurta.RecommendWindows(day, WindowRuleFromPurpose(rule), tara)
}
