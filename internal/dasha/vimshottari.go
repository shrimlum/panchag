// Package dasha computes Vimshottari dasha periods from the Moon's nakshatra.
package dasha

import (
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	nakshatraWidth = 360.0 / 27.0
	cycleYears     = 120.0
	treeDepth      = 4 // maha → antar → pratyantar → sookshma
)

// Years for each mahadasha lord (Vimshottari 120-year cycle).
var mahaYears = []struct {
	Lord  string
	Years float64
}{
	{"Ketu", 7}, {"Venus", 20}, {"Sun", 6}, {"Moon", 10},
	{"Mars", 7}, {"Rahu", 18}, {"Jupiter", 16}, {"Saturn", 19}, {"Mercury", 17},
}

// nakshatra 0–26 → starting mahadasha lord index in mahaYears.
var nakLordIndex = []int{
	0, 1, 2, 3, 4, 5, 6, 7, 8, // Ashwini…Ashlesha
	0, 1, 2, 3, 4, 5, 6, 7, 8, // Magha…Jyeshtha
	0, 1, 2, 3, 4, 5, 6, 7, 8, // Mula…Revati
}

// Period is one dasha level span.
type Period struct {
	Lord  string    `json:"lord"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Node is a nested dasha period with optional children.
type Node struct {
	Lord     string    `json:"lord"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Children []Node    `json:"children,omitempty"`
}

type span struct {
	lord  string
	start time.Time
	end   time.Time
	years float64
	idx   int
}

// Result is the current Vimshottari path at a moment plus the full nested tree.
type Result struct {
	Mahadasha          Period  `json:"mahadasha"`
	Antardasha        Period  `json:"antardasha"`
	Pratyantardasha    Period  `json:"pratyantardasha"`
	Sookshmadasha      Period  `json:"sookshmadasha"`
	BirthNakshatra     int     `json:"birth_nakshatra"` // 1–27
	BalanceAtBirthYrs float64 `json:"balance_at_birth_years"`
	Mahadashas         []Node  `json:"mahadashas"`
}

// FromMoonLongitude computes dashas given birth Moon sidereal longitude and times.
func FromMoonLongitude(moonLon float64, birth, at time.Time) (*Result, error) {
	if !at.After(birth) && !at.Equal(birth) {
		at = birth
	}
	moonLon = ephemeris.Norm360(moonLon)
	nIdx := int(math.Floor(moonLon / nakshatraWidth))
	if nIdx >= 27 {
		nIdx = 26
	}
	elapsedInNak := math.Mod(moonLon, nakshatraWidth)
	remainingFrac := 1 - elapsedInNak/nakshatraWidth
	lordIdx := nakLordIndex[nIdx]
	fullFirst := mahaYears[lordIdx].Years
	balanceYrs := remainingFrac * fullFirst

	mahas := buildMahas(birth, lordIdx, balanceYrs)
	tree := make([]Node, 0, len(mahas))
	for _, m := range mahas {
		tree = append(tree, expandNode(m, mahaYears[m.idx].Years, treeDepth))
	}

	maha, ok := findSpan(mahas, at)
	if !ok {
		return nil, fmt.Errorf("dasha: no mahadasha covering %v", at)
	}
	fullMaha := mahaYears[maha.idx].Years
	antars := nestedPeriods(maha, maha.idx, fullMaha)
	antar, ok := findSpan(antars, at)
	if !ok {
		return nil, fmt.Errorf("dasha: no antardasha covering %v", at)
	}
	fullAntar := fullMaha * (mahaYears[antar.idx].Years / cycleYears)
	pratys := nestedPeriods(antar, antar.idx, fullAntar)
	praty, ok := findSpan(pratys, at)
	if !ok {
		praty = antar
	}
	fullPraty := fullAntar * (mahaYears[praty.idx].Years / cycleYears)
	sooks := nestedPeriods(praty, praty.idx, fullPraty)
	sook, ok := findSpan(sooks, at)
	if !ok {
		sook = praty
	}

	return &Result{
		Mahadasha:          periodFromSpan(maha),
		Antardasha:        periodFromSpan(antar),
		Pratyantardasha:    periodFromSpan(praty),
		Sookshmadasha:      periodFromSpan(sook),
		BirthNakshatra:     nIdx + 1,
		BalanceAtBirthYrs: balanceYrs,
		Mahadashas:         tree,
	}, nil
}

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

func yearsDuration(years float64) time.Duration {
	days := years * 365.2425
	return time.Duration(days * float64(24*time.Hour))
}

func yearsBetween(a, b time.Time) float64 {
	return b.Sub(a).Hours() / 24.0 / 365.2425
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
