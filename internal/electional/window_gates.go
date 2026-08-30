package electional

import (
	"context"
	"slices"
)

// ApplyWindowGates drops windows failing window-start anga or combust rules.
func ApplyWindowGates(ctx context.Context, sampler AngasSampler, wins []ScoredWindow, rule PurposeRule) ([]ScoredWindow, error) {
	if len(wins) == 0 || !needsWindowAngaGates(rule) {
		return wins, nil
	}
	if sampler == nil {
		return wins, nil
	}
	out := make([]ScoredWindow, 0, len(wins))
	for _, w := range wins {
		angas, err := sampler(ctx, w.Start)
		if err != nil {
			return nil, err
		}
		if windowAngasForbidden(rule, angas) {
			continue
		}
		out = append(out, w)
	}
	return out, nil
}

func needsWindowAngaGates(rule PurposeRule) bool {
	return len(rule.ForbidWindowNakshatras) > 0 ||
		len(rule.ForbidCombustAtWindow) > 0 ||
		len(rule.ForbidKaranas) > 0 ||
		rule.ForbidYogaQuality != ""
}

func windowAngasForbidden(rule PurposeRule, a AngasAt) bool {
	if rule.ForbidYogaQuality != "" && a.YogaQuality == rule.ForbidYogaQuality {
		return true
	}
	for _, k := range rule.ForbidKaranas {
		if k == a.KaranaName {
			return true
		}
	}
	if len(rule.ForbidWindowNakshatras) > 0 && a.Nakshatra > 0 {
		if slices.Contains(rule.ForbidWindowNakshatras, a.Nakshatra) {
			return true
		}
	}
	for _, body := range rule.ForbidCombustAtWindow {
		switch body {
		case "Shukra":
			if a.ShukraCombust {
				return true
			}
		case "Guru":
			if a.GuruCombust {
				return true
			}
		}
	}
	return false
}
