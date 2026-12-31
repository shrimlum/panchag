package rashifal

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// SchemeMoonSignGocharaV2 is the current gochara scheme (sectors + score explain).
const SchemeMoonSignGocharaV2 = "moon_sign_gochara_v2"

// SchemeMoonSignGocharaV1 is the legacy scheme id (scores only).
const SchemeMoonSignGocharaV1 = "moon_sign_gochara_v1"

// Tier is a coarse favorability band for moon-sign gochara.
type Tier string

const (
	TierFavorable   Tier = "favorable"
	TierMixed       Tier = "mixed"
	TierChallenging Tier = "challenging"
)

// PlanetRashis holds whole-sign numbers 1–12 for grahas at one instant.
type PlanetRashis struct {
	Sun, Moon, Mercury, Venus, Mars, Jupiter, Saturn, Rahu, Ketu int
}

// SignEntry is one janma Chandra rashi's gochara snapshot.
type SignEntry struct {
	Rashi          int            `json:"rashi"`
	NameEN         string         `json:"name_en"`
	NameNE         string         `json:"name_ne"`
	ChandraBalam   bool           `json:"chandra_balam"`
	Houses         map[string]int `json:"houses"`
	Score          float64        `json:"score"`
	Tier           Tier           `json:"tier"`
	Factors        []string       `json:"factors"`
	Sectors        Sectors        `json:"sectors"`
	Topics         []Topic        `json:"topics"`
	SummaryEN      string         `json:"summary_en,omitempty"`
	SummaryNE      string         `json:"summary_ne,omitempty"`
	ScoreExplainEN string         `json:"score_explain_en,omitempty"`
	ScoreExplainNE string         `json:"score_explain_ne,omitempty"`
}

// houseFromJanma returns whole-sign house 1–12 of planetRashi counted from janma.
func houseFromJanma(janma, planetRashi int) int {
	return ((planetRashi - janma + 12) % 12) + 1
}

func tierFromScore(score float64) Tier {
	switch {
	case score >= 1:
		return TierFavorable
	case score <= -1:
		return TierChallenging
	default:
		return TierMixed
	}
}

// ScoreSign applies moon_sign_gochara_v2 heuristics for one janma rashi
// (popular first-pass gochara, not classical phalit-complete).
func ScoreSign(janma int, p PlanetRashis) (SignEntry, error) {
	if janma < 1 || janma > 12 {
		return SignEntry{}, fmt.Errorf("rashifal: janma rashi out of range")
	}
	cb, err := muhurta.Chandrabalam(janma, p.Moon)
	if err != nil {
		return SignEntry{}, err
	}

	houses := map[string]int{
		"sun":     houseFromJanma(janma, p.Sun),
		"moon":    houseFromJanma(janma, p.Moon),
		"mercury": houseFromJanma(janma, p.Mercury),
		"venus":   houseFromJanma(janma, p.Venus),
		"mars":    houseFromJanma(janma, p.Mars),
		"jupiter": houseFromJanma(janma, p.Jupiter),
		"saturn":  houseFromJanma(janma, p.Saturn),
		"rahu":    houseFromJanma(janma, p.Rahu),
		"ketu":    houseFromJanma(janma, p.Ketu),
	}

	var score float64
	var factors []string
	if cb.Auspicious {
		score++
		factors = append(factors, "chandra_balam")
	}
	jh := houses["jupiter"]
	switch jh {
	case 2, 5, 7, 9, 11:
		score++
		factors = append(factors, fmt.Sprintf("jupiter_%d", jh))
	}
	sh := houses["saturn"]
	switch sh {
	case 1, 8, 12:
		score--
		factors = append(factors, fmt.Sprintf("saturn_%d", sh))
	}
	rh := houses["rahu"]
	switch rh {
	case 1, 8, 12:
		score--
		factors = append(factors, fmt.Sprintf("rahu_%d", rh))
	}

	tier := tierFromScore(score)
	sectors := ClassifySectors(houses, cb.Auspicious)
	topics := BuildTopics(sectors)
	sumEN, sumNE := BuildSummary(sectors)
	exEN, exNE := ExplainScore(score, tier, factors)

	return SignEntry{
		Rashi:          janma,
		NameEN:         sankranti.RashiNameEN(janma),
		NameNE:         sankranti.RashiNameNE(janma),
		ChandraBalam:   cb.Auspicious,
		Houses:         houses,
		Score:          score,
		Tier:           tier,
		Factors:        factors,
		Sectors:        sectors,
		Topics:         topics,
		SummaryEN:      sumEN,
		SummaryNE:      sumNE,
		ScoreExplainEN: exEN,
		ScoreExplainNE: exNE,
	}, nil
}

// ScoreAllSigns returns entries for janma rashis 1–12 (or a single filter).
func ScoreAllSigns(p PlanetRashis, filterRashi int) ([]SignEntry, error) {
	if filterRashi != 0 && (filterRashi < 1 || filterRashi > 12) {
		return nil, fmt.Errorf("rashifal: rashi filter out of range")
	}
	out := make([]SignEntry, 0, 12)
	for j := 1; j <= 12; j++ {
		if filterRashi != 0 && j != filterRashi {
			continue
		}
		e, err := ScoreSign(j, p)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}
