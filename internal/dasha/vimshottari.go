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
	Mahadasha         Period  `json:"mahadasha"`
	Antardasha        Period  `json:"antardasha"`
	Pratyantardasha   Period  `json:"pratyantardasha"`
	Sookshmadasha     Period  `json:"sookshmadasha"`
	BirthNakshatra    int     `json:"birth_nakshatra"` // 1–27
	BalanceAtBirthYrs float64 `json:"balance_at_birth_years"`
	Mahadashas        []Node  `json:"mahadashas"`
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
		Mahadasha:         periodFromSpan(maha),
		Antardasha:        periodFromSpan(antar),
		Pratyantardasha:   periodFromSpan(praty),
		Sookshmadasha:     periodFromSpan(sook),
		BirthNakshatra:    nIdx + 1,
		BalanceAtBirthYrs: balanceYrs,
		Mahadashas:        tree,
	}, nil
}

func yearsDuration(years float64) time.Duration {
	days := years * 365.2425
	return time.Duration(days * float64(24*time.Hour))
}

func yearsBetween(a, b time.Time) float64 {
	return b.Sub(a).Hours() / 24.0 / 365.2425
}
