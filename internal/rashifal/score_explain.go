package rashifal

import (
	"fmt"
	"strconv"
	"strings"
)

// ScoreGuide documents how moon_sign_gochara_v2 scoring works (once per response).
type ScoreGuide struct {
	Scheme  string            `json:"scheme"`
	RulesEN []string          `json:"rules_en"`
	RulesNE []string          `json:"rules_ne"`
	TiersEN map[string]string `json:"tiers_en"`
	TiersNE map[string]string `json:"tiers_ne"`
}

// ScoreGuideV2 returns the static scoring guide for the current scheme.
func ScoreGuideV2() ScoreGuide {
	return ScoreGuide{
		Scheme: SchemeMoonSignGocharaV2,
		RulesEN: []string{
			"+1 when Chandra balam is present",
			"+1 when Jupiter is in house 2, 5, 7, 9, or 11 from Moon sign",
			"−1 when Saturn is in house 1, 8, or 12",
			"−1 when Rahu is in house 1, 8, or 12",
		},
		RulesNE: []string{
			"चन्द्र बलम हुँदा +१",
			"गुरु चन्द्र राशिबाट २, ५, ७, ९ वा ११ औं भावमा हुँदा +१",
			"शनि १, ८ वा १२ औं भावमा हुँदा −१",
			"राहु १, ८ वा १२ औं भावमा हुँदा −१",
		},
		TiersEN: map[string]string{
			"favorable":   "score ≥ 1",
			"mixed":       "−1 < score < 1",
			"challenging": "score ≤ −1",
		},
		TiersNE: map[string]string{
			"favorable":   "अंक ≥ १",
			"mixed":       "−१ < अंक < १",
			"challenging": "अंक ≤ −१",
		},
	}
}

// ExplainScore builds bilingual text describing score, tier, and factor contributions.
func ExplainScore(score float64, tier Tier, factors []string) (en, ne string) {
	scoreStr := formatScore(score)
	enParts := []string{fmt.Sprintf("Score %s (%s)", scoreStr, tier)}
	neParts := []string{fmt.Sprintf("अंक %s (%s)", scoreStr, tierNE(tier))}

	var enContrib, neContrib []string
	for _, f := range factors {
		if e, n, ok := explainFactor(f); ok {
			enContrib = append(enContrib, e)
			neContrib = append(neContrib, n)
		}
	}
	if len(enContrib) == 0 {
		enParts = append(enParts, "no scored contributions")
		neParts = append(neParts, "अंकमा योगदान गर्ने कारक छैन")
	} else {
		enParts = append(enParts, strings.Join(enContrib, "; "))
		neParts = append(neParts, strings.Join(neContrib, "; "))
	}
	return strings.Join(enParts, ": ") + ".", strings.Join(neParts, ": ") + "।"
}

func tierNE(t Tier) string {
	switch t {
	case TierFavorable:
		return "अनुकूल"
	case TierChallenging:
		return "सावधान"
	default:
		return "मिश्रित"
	}
}

func formatScore(score float64) string {
	if score == float64(int(score)) {
		return strconv.Itoa(int(score))
	}
	return fmt.Sprintf("%.1f", score)
}

func explainFactor(f string) (en, ne string, ok bool) {
	switch {
	case f == "chandra_balam":
		return "+1 Chandra balam", "+१ चन्द्र बलम", true
	case strings.HasPrefix(f, "jupiter_"):
		h := strings.TrimPrefix(f, "jupiter_")
		sec := sectorByHouse(atoiHouse(h))
		return fmt.Sprintf("+1 Jupiter in %s (%s)", ordinal(h), strings.ToLower(sec.LabelEN)),
			fmt.Sprintf("+१ गुरु %s औं भाव (%s)", h, sec.LabelNE), true
	case strings.HasPrefix(f, "saturn_"):
		h := strings.TrimPrefix(f, "saturn_")
		sec := sectorByHouse(atoiHouse(h))
		return fmt.Sprintf("−1 Saturn in %s (%s)", ordinal(h), strings.ToLower(sec.LabelEN)),
			fmt.Sprintf("−१ शनि %s औं भाव (%s)", h, sec.LabelNE), true
	case strings.HasPrefix(f, "rahu_"):
		h := strings.TrimPrefix(f, "rahu_")
		sec := sectorByHouse(atoiHouse(h))
		return fmt.Sprintf("−1 Rahu in %s (%s)", ordinal(h), strings.ToLower(sec.LabelEN)),
			fmt.Sprintf("−१ राहु %s औं भाव (%s)", h, sec.LabelNE), true
	default:
		return "", "", false
	}
}

func ordinal(nStr string) string {
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return nStr + "th"
	}
	switch n % 100 {
	case 11, 12, 13:
		return fmt.Sprintf("%dth", n)
	}
	switch n % 10 {
	case 1:
		return fmt.Sprintf("%dst", n)
	case 2:
		return fmt.Sprintf("%dnd", n)
	case 3:
		return fmt.Sprintf("%drd", n)
	default:
		return fmt.Sprintf("%dth", n)
	}
}

func atoiHouse(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
