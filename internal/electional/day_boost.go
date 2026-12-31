package electional

import (
	"fmt"
	"slices"
)

const (
	boostWeekdayPoints   = 3
	boostTithiPoints     = 5
	boostNakshatraPoints = 5
)

// RuleNeedsPanchangSnapshot reports whether sunrise angas must be loaded from panchang.
func RuleNeedsPanchangSnapshot(rule PurposeRule) bool {
	return RuleNeedsGates(rule) || RuleHasDayBoosts(rule)
}

// RuleHasDayBoosts reports whether sunrise angas should boost window scores.
func RuleHasDayBoosts(rule PurposeRule) bool {
	return len(rule.BoostWeekdays) > 0 ||
		len(rule.BoostTithis) > 0 ||
		len(rule.BoostNakshatras) > 0
}

// ApplyDayBoosts adds calendar bonuses to every window on an eligible day.
func ApplyDayBoosts(wins []ScoredWindow, snap DaySnapshot, rule PurposeRule) []ScoredWindow {
	if len(wins) == 0 || !RuleHasDayBoosts(rule) {
		return wins
	}
	out := make([]ScoredWindow, len(wins))
	for i, w := range wins {
		out[i] = w
		if len(rule.BoostWeekdays) > 0 && slices.Contains(rule.BoostWeekdays, int(snap.Weekday)) {
			out[i].Score += boostWeekdayPoints
			out[i].MatchedRules = append(out[i].MatchedRules,
				fmt.Sprintf("boost:weekday:%s", snap.Weekday.String()[:3]))
		}
		if snap.Tithi > 0 && len(rule.BoostTithis) > 0 && slices.Contains(rule.BoostTithis, snap.Tithi) {
			out[i].Score += boostTithiPoints
			out[i].MatchedRules = append(out[i].MatchedRules,
				fmt.Sprintf("boost:tithi:%d", snap.Tithi))
		}
		if snap.Nakshatra > 0 && len(rule.BoostNakshatras) > 0 && slices.Contains(rule.BoostNakshatras, snap.Nakshatra) {
			out[i].Score += boostNakshatraPoints
			out[i].MatchedRules = append(out[i].MatchedRules,
				fmt.Sprintf("boost:nakshatra:%d", snap.Nakshatra))
		}
	}
	return out
}
