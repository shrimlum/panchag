package rashifal

import (
	"fmt"
	"sort"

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
	Rashi           int            `json:"rashi"`
	NameEN          string         `json:"name_en"`
	NameNE          string         `json:"name_ne"`
	ChandraBalam    bool           `json:"chandra_balam"`
	Houses          map[string]int `json:"houses"`
	Score           float64        `json:"score"`
	Tier            Tier           `json:"tier"`
	Factors         []string       `json:"factors"`
	Sectors         Sectors        `json:"sectors"`
	Topics          []Topic        `json:"topics"`
	SummaryEN       string         `json:"summary_en,omitempty"`
	SummaryNE       string         `json:"summary_ne,omitempty"`
	ScoreExplainEN  string         `json:"score_explain_en,omitempty"`
	ScoreExplainNE  string         `json:"score_explain_ne,omitempty"`
}

// houseFromJanma returns whole-sign house 1–12 of planetRashi counted from janma.
func houseFromJanma(janma, planetRashi int) int {
	return ((planetRashi-janma+12)%12) + 1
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

// ScoreSign applies moon_sign_gochara_v2 heuristics for one janma rashi.
//
// First-pass popular gochara rules (not classical phalit-complete):
//   - +1 if Chandra balam present (Moon in 1/3/6/7/10/11 from janma)
//   - +1 if Jupiter in 2/5/7/9/11
//   - −1 if Saturn in 1/8/12
//   - −1 if Rahu in 1/8/12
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

// aggregateSigns averages daily scores and unions factors/sectors seen on at least minDays samples.
func aggregateSigns(daily [][]SignEntry, minFactorDays int) []SignEntry {
	if len(daily) == 0 {
		return nil
	}
	nSigns := len(daily[0])
	type acc struct {
		sum      float64
		cbTrue   int
		count    int
		houses   map[string]int
		nameEN   string
		nameNE   string
		rashi    int
		factors  map[string]int
		sectors  []Sectors
	}
	accs := make([]acc, nSigns)
	for i := range accs {
		accs[i].factors = map[string]int{}
	}
	for _, day := range daily {
		for i, e := range day {
			if i >= nSigns {
				break
			}
			a := &accs[i]
			a.rashi = e.Rashi
			a.nameEN = e.NameEN
			a.nameNE = e.NameNE
			a.sum += e.Score
			a.count++
			if e.ChandraBalam {
				a.cbTrue++
			}
			a.houses = e.Houses
			for _, f := range e.Factors {
				a.factors[f]++
			}
			a.sectors = append(a.sectors, e.Sectors)
		}
	}
	out := make([]SignEntry, 0, nSigns)
	for _, a := range accs {
		if a.count == 0 {
			continue
		}
		mean := a.sum / float64(a.count)
		mean = float64(int(mean*10+copysignHalf(mean))) / 10
		var factors []string
		for f, c := range a.factors {
			if c >= minFactorDays {
				factors = append(factors, f)
			}
		}
		sort.Strings(factors)
		tier := tierFromScore(mean)
		sectors := AggregateSectors(a.sectors, minFactorDays)
		topics := BuildTopics(sectors)
		sumEN, sumNE := BuildSummary(sectors)
		exEN, exNE := ExplainScore(mean, tier, factors)
		out = append(out, SignEntry{
			Rashi:          a.rashi,
			NameEN:         a.nameEN,
			NameNE:         a.nameNE,
			ChandraBalam:   a.cbTrue*2 >= a.count,
			Houses:         a.houses,
			Score:          mean,
			Tier:           tier,
			Factors:        factors,
			Sectors:        sectors,
			Topics:         topics,
			SummaryEN:      sumEN,
			SummaryNE:      sumNE,
			ScoreExplainEN: exEN,
			ScoreExplainNE: exNE,
		})
	}
	return out
}

func copysignHalf(b float64) float64 {
	if b < 0 {
		return -0.5
	}
	return 0.5
}
