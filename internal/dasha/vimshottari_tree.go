package dasha

import "time"

// buildMahas returns mahadashas covering one classical 120-year cycle from the
// virtual start of the opening mahadasha (partial first + following full mahas).
func buildMahas(birth time.Time, lordIdx int, balanceYrs float64) []span {
	fullFirst := mahaYears[lordIdx].Years
	virtualStart := birth.Add(-yearsDuration(fullFirst - balanceYrs))
	cycleEnd := virtualStart.Add(yearsDuration(cycleYears))

	firstEnd := birth.Add(yearsDuration(balanceYrs))
	if firstEnd.After(cycleEnd) {
		firstEnd = cycleEnd
	}
	mahas := []span{{
		lord: mahaYears[lordIdx].Lord, start: birth, end: firstEnd,
		years: yearsBetween(birth, firstEnd), idx: lordIdx,
	}}
	t0 := firstEnd
	idx := (lordIdx + 1) % 9
	for t0.Before(cycleEnd) {
		y := mahaYears[idx].Years
		end := t0.Add(yearsDuration(y))
		if end.After(cycleEnd) {
			end = cycleEnd
		}
		if !t0.Before(end) {
			break
		}
		mahas = append(mahas, span{
			lord: mahaYears[idx].Lord, start: t0, end: end,
			years: yearsBetween(t0, end), idx: idx,
		})
		t0 = end
		idx = (idx + 1) % 9
	}
	return mahas
}

func expandNode(s span, fullYears float64, depthLeft int) Node {
	n := Node{Lord: s.lord, Start: s.start, End: s.end}
	if depthLeft <= 1 {
		return n
	}
	subs := nestedPeriods(s, s.idx, fullYears)
	n.Children = make([]Node, 0, len(subs))
	for _, sub := range subs {
		childFull := fullYears * (mahaYears[sub.idx].Years / cycleYears)
		n.Children = append(n.Children, expandNode(sub, childFull, depthLeft-1))
	}
	return n
}

func periodFromSpan(s span) Period {
	return Period{Lord: s.lord, Start: s.start, End: s.end}
}

// nestedPeriods builds the 9 sub-periods of a full parent cycle (length fullYears
// ending at parent.end), then clips to [parent.start, parent.end]. This yields
// classical remaining-balance antars/pratyantars for a partial opening mahadasha.
func nestedPeriods(parent span, startLordIdx int, fullYears float64) []span {
	if fullYears <= 0 {
		fullYears = parent.years
	}
	virtualStart := parent.end.Add(-yearsDuration(fullYears))
	var out []span
	t := virtualStart
	idx := startLordIdx
	for i := 0; i < 9; i++ {
		frac := mahaYears[idx].Years / cycleYears
		y := fullYears * frac
		end := t.Add(yearsDuration(y))
		if i == 8 {
			end = parent.end
		}
		cs, ce := t, end
		if cs.Before(parent.start) {
			cs = parent.start
		}
		if ce.After(parent.end) {
			ce = parent.end
		}
		if cs.Before(ce) {
			out = append(out, span{
				lord:  mahaYears[idx].Lord,
				start: cs,
				end:   ce,
				years: yearsBetween(cs, ce),
				idx:   idx,
			})
		}
		t = end
		idx = (idx + 1) % 9
	}
	return out
}

func findSpan(spans []span, at time.Time) (span, bool) {
	for _, s := range spans {
		if (at.Equal(s.start) || at.After(s.start)) && at.Before(s.end) {
			return s, true
		}
	}
	if len(spans) > 0 && at.Equal(spans[len(spans)-1].end) {
		return spans[len(spans)-1], true
	}
	return span{}, false
}
