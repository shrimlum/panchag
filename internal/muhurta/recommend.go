package muhurta

import "sort"

// RecommendWindows ranks auspicious Choghadiya segments after subtracting avoid intervals.
func RecommendWindows(day *DailyResult, rule WindowRule, tara *TaraResult) []RecommendedWindow {
	if day == nil {
		return nil
	}
	if rule.RequireAuspTara && (tara == nil || !tara.Auspicious) {
		return nil
	}

	prefer := stringSet(rule.PreferChoghadiya)
	if len(prefer) == 0 {
		prefer["Amrit"] = true
		prefer["Shubh"] = true
		prefer["Labh"] = true
	}
	forbidCore := stringSet(rule.ForbidCore)
	boost := stringSet(rule.BoostWindows)
	preferHora := stringSet(rule.PreferHoraLords)
	preferLagna := stringSet(rule.PreferLagnaSigns)

	panchakActive := false
	vinchudoActive := false
	for _, f := range day.DayFlags {
		switch f.Name {
		case "Panchak":
			panchakActive = f.Active
		case "Vinchudo":
			vinchudoActive = f.Active
		}
	}
	if rule.ForbidVinchudo && vinchudoActive {
		return nil
	}

	var forbids []interval
	for _, w := range day.Core {
		if forbidCore[w.Name] {
			forbids = append(forbids, interval{w.Start, w.End})
		}
	}
	for _, y := range day.Yogas {
		if rule.ForbidGandaMool && y.Name == "Ganda Mool" {
			forbids = append(forbids, interval{y.Start, y.End})
		}
	}
	for _, c := range day.Choghadiya {
		if rule.ForbidVela && (c.KaalVela || c.VaarVela || c.KaalRatri) {
			forbids = append(forbids, interval{c.Start, c.End})
		}
	}

	var candidates []RecommendedWindow
	for _, c := range day.Choghadiya {
		if !prefer[string(c.Kind)] {
			continue
		}
		if rule.ForbidVela && (c.KaalVela || c.VaarVela || c.KaalRatri) {
			continue
		}
		segs := subtractIntervals(interval{c.Start, c.End}, forbids)
		if panchakActive && rule.RequirePanchakaRah {
			segs = intersectWithRahita(segs, day.PanchakaRahita)
		}
		for _, seg := range segs {
			if !seg.end.After(seg.start) {
				continue
			}
			sw := RecommendedWindow{
				Start: seg.start, End: seg.end,
				Score: 10, Choghadiya: string(c.Kind),
				MatchedRules: []string{"choghadiya:" + string(c.Kind)},
			}
			if c.Auspicious {
				sw.Score += 5
			}
			for _, w := range day.Core {
				if !boost[w.Name] {
					continue
				}
				if overlaps(seg, interval{w.Start, w.End}) {
					sw.Score += 8
					sw.MatchedRules = append(sw.MatchedRules, "boost:"+w.Name)
				}
			}
			for _, y := range day.Yogas {
				if !boost[y.Name] || !y.Auspicious {
					continue
				}
				if overlaps(seg, interval{y.Start, y.End}) {
					sw.Score += 6
					sw.MatchedRules = append(sw.MatchedRules, "boost:"+y.Name)
				}
			}
			for _, h := range day.Hora {
				if !overlaps(seg, interval{h.Start, h.End}) {
					continue
				}
				sw.HoraLord = h.Lord
				if preferHora[h.Lord] {
					sw.Score += 4
					sw.MatchedRules = append(sw.MatchedRules, "hora:"+h.Lord)
				}
				break
			}
			for _, lg := range day.UdayaLagna {
				if !overlaps(seg, interval{lg.Start, lg.End}) {
					continue
				}
				sw.LagnaSign = lg.Sign
				if preferLagna[lg.Sign] {
					sw.Score += 3
					sw.MatchedRules = append(sw.MatchedRules, "lagna:"+lg.Sign)
				}
				break
			}
			if tara != nil && tara.Auspicious {
				sw.Score += 3
				sw.MatchedRules = append(sw.MatchedRules, "tara:"+tara.Name)
			}
			candidates = append(candidates, sw)
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		return candidates[i].Start.Before(candidates[j].Start)
	})
	return candidates
}

// TopRecommendedWindows returns up to limit ranked windows from RecommendWindows.
func TopRecommendedWindows(day *DailyResult, rule WindowRule, tara *TaraResult, limit int) []RecommendedWindow {
	wins := RecommendWindows(day, rule, tara)
	if limit <= 0 || len(wins) <= limit {
		return wins
	}
	return wins[:limit]
}

func stringSet(vals []string) map[string]bool {
	m := make(map[string]bool, len(vals))
	for _, v := range vals {
		m[v] = true
	}
	return m
}
