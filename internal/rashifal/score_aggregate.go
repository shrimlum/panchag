package rashifal

import "sort"

// aggregateSigns averages daily scores and unions factors/sectors seen on at least minDays samples.
func aggregateSigns(daily [][]SignEntry, minFactorDays int) []SignEntry {
	if len(daily) == 0 {
		return nil
	}
	nSigns := len(daily[0])
	type acc struct {
		sum     float64
		cbTrue  int
		count   int
		houses  map[string]int
		nameEN  string
		nameNE  string
		rashi   int
		factors map[string]int
		sectors []Sectors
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
