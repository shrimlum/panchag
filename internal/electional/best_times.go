package electional

import (
	"sort"
	"time"
)

const (
	defaultBestTimesN          = 3
	defaultBestScoreFraction   = 0.8
	defaultBestTimesMergeGap   = 2 * time.Minute
)

// BestTimes returns up to n curated windows from a ranked list.
func BestTimes(wins []ScoredWindow, n int) []ScoredWindow {
	if n <= 0 {
		n = defaultBestTimesN
	}
	if len(wins) == 0 {
		return nil
	}
	topScore := wins[0].Score
	minScore := int(float64(topScore) * defaultBestScoreFraction)
	var picked []ScoredWindow
	for _, w := range wins {
		if len(picked) >= n {
			break
		}
		if w.Score < minScore && len(picked) > 0 {
			break
		}
		picked = append(picked, w)
	}
	return mergeAdjacent(picked)
}

func mergeAdjacent(wins []ScoredWindow) []ScoredWindow {
	if len(wins) <= 1 {
		return wins
	}
	out := []ScoredWindow{wins[0]}
	for i := 1; i < len(wins); i++ {
		prev := &out[len(out)-1]
		cur := wins[i]
		if prev.Choghadiya != "" && prev.Choghadiya == cur.Choghadiya &&
			cur.Start.Sub(prev.End) <= defaultBestTimesMergeGap {
			if cur.End.After(prev.End) {
				prev.End = cur.End
			}
			if cur.Score > prev.Score {
				prev.Score = cur.Score
			}
			continue
		}
		out = append(out, cur)
	}
	return out
}

// RankDays sorts eligible day evaluations by best window score descending.
func RankDays(days []DayEvaluation) []MonthDayResult {
	var ranked []MonthDayResult
	for _, d := range days {
		if !d.Eligible || len(d.Windows) == 0 {
			continue
		}
		best := d.Windows[0]
		for _, w := range d.Windows[1:] {
			if w.Score > best.Score {
				best = w
			}
		}
		ranked = append(ranked, MonthDayResult{
			Date: d.Date, Tithi: d.Tithi, Nakshatra: d.Nakshatra,
			BestScore: best.Score, BestTime: &best, WindowCount: len(d.Windows),
		})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].BestScore != ranked[j].BestScore {
			return ranked[i].BestScore > ranked[j].BestScore
		}
		return ranked[i].Date < ranked[j].Date
	})
	return ranked
}
