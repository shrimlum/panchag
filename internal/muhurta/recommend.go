package muhurta

import (
	"sort"
	"time"
)

// WindowRule configures Choghadiya-based window recommendation.
type WindowRule struct {
	PreferChoghadiya   []string
	ForbidCore         []string
	ForbidVela         bool
	ForbidGandaMool    bool
	ForbidVinchudo     bool
	RequirePanchakaRah bool
	BoostWindows       []string
	PreferHoraLords    []string
	PreferLagnaSigns   []string
	RequireAuspTara    bool
}

// RecommendedWindow is one scored interval after subtracting avoid periods.
type RecommendedWindow struct {
	Start        time.Time `json:"start_time"`
	End          time.Time `json:"end_time"`
	StartLocal   string    `json:"start_local,omitempty"`
	EndLocal     string    `json:"end_local,omitempty"`
	Score        int       `json:"score"`
	MatchedRules []string  `json:"matched_rules"`
	Choghadiya   string    `json:"choghadiya,omitempty"`
	HoraLord     string    `json:"hora_lord,omitempty"`
	LagnaSign    string    `json:"lagna_sign,omitempty"`
}

type interval struct {
	start, end time.Time
}

const defaultGoodWindowsLimit = 10

// DefaultDailyRule is the generic intraday rule (Amrit/Shubh/Labh minus Rahu etc.).
func DefaultDailyRule() WindowRule {
	return WindowRule{
		PreferChoghadiya: []string{"Amrit", "Shubh", "Labh"},
		ForbidCore: []string{
			"Rahu Kalam", "Yamaganda", "Gulika", "Dur Muhurtam",
		},
		ForbidVela:         true,
		ForbidGandaMool:    true,
		ForbidVinchudo:     true,
		RequirePanchakaRah: true,
		BoostWindows: []string{
			"Abhijit", "Vijaya Muhurta", "Amrit Kalam", "Brahma Muhurta",
			"Sarvartha Siddhi Yoga", "Godhuli Muhurta",
		},
		PreferHoraLords: []string{"Jupiter", "Venus", "Mercury", "Sun", "Moon"},
	}
}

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

func overlaps(a, b interval) bool {
	return a.start.Before(b.end) && b.start.Before(a.end)
}

func subtractIntervals(base interval, cuts []interval) []interval {
	cur := []interval{base}
	for _, cut := range cuts {
		var next []interval
		for _, seg := range cur {
			next = append(next, subtractOne(seg, cut)...)
		}
		cur = next
	}
	return cur
}

func subtractOne(seg, cut interval) []interval {
	if !overlaps(seg, cut) {
		return []interval{seg}
	}
	var out []interval
	if cut.start.After(seg.start) {
		out = append(out, interval{seg.start, cut.start})
	}
	if cut.end.Before(seg.end) {
		out = append(out, interval{cut.end, seg.end})
	}
	return out
}

func intersectWithRahita(segs []interval, rahita []PanchakaRahitaWindow) []interval {
	if len(rahita) == 0 {
		return nil
	}
	var out []interval
	for _, seg := range segs {
		for _, r := range rahita {
			iv := intersect(seg, interval{r.Start, r.End})
			if iv.end.After(iv.start) {
				out = append(out, iv)
			}
		}
	}
	return out
}

func intersect(a, b interval) interval {
	start := a.start
	if b.start.After(start) {
		start = b.start
	}
	end := a.end
	if b.end.Before(end) {
		end = b.end
	}
	return interval{start, end}
}
