// Package dasha computes Vimshottari dasha periods from the Moon's nakshatra.
package dasha

import (
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

const nakshatraWidth = 360.0 / 27.0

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

type span struct {
	lord  string
	start time.Time
	end   time.Time
	years float64
	idx   int
}

// Result is current Vimshottari hierarchy at a moment.
type Result struct {
	Mahadasha          Period  `json:"mahadasha"`
	Antardasha        Period  `json:"antardasha"`
	Pratyantardasha    Period  `json:"pratyantardasha"`
	BirthNakshatra     int     `json:"birth_nakshatra"` // 1–27
	BalanceAtBirthYrs float64 `json:"balance_at_birth_years"`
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
	balanceYrs := remainingFrac * mahaYears[lordIdx].Years

	var mahas []span
	firstEnd := birth.Add(yearsDuration(balanceYrs))
	mahas = append(mahas, span{mahaYears[lordIdx].Lord, birth, firstEnd, balanceYrs, lordIdx})
	t0 := firstEnd
	idx := (lordIdx + 1) % 9
	for len(mahas) < 20 {
		y := mahaYears[idx].Years
		end := t0.Add(yearsDuration(y))
		mahas = append(mahas, span{mahaYears[idx].Lord, t0, end, y, idx})
		t0 = end
		idx = (idx + 1) % 9
		if t0.After(at.AddDate(50, 0, 0)) {
			break
		}
	}

	maha, ok := findSpan(mahas, at)
	if !ok {
		return nil, fmt.Errorf("dasha: no mahadasha covering %v", at)
	}

	antars := subPeriods(maha, maha.idx)
	antar, ok := findSpan(antars, at)
	if !ok {
		return nil, fmt.Errorf("dasha: no antardasha covering %v", at)
	}
	pratys := subPeriods(antar, antar.idx)
	praty, ok := findSpan(pratys, at)
	if !ok {
		praty = antar
	}

	return &Result{
		Mahadasha:          Period{Lord: maha.lord, Start: maha.start, End: maha.end},
		Antardasha:        Period{Lord: antar.lord, Start: antar.start, End: antar.end},
		Pratyantardasha:    Period{Lord: praty.lord, Start: praty.start, End: praty.end},
		BirthNakshatra:     nIdx + 1,
		BalanceAtBirthYrs: balanceYrs,
	}, nil
}

func yearsDuration(years float64) time.Duration {
	days := years * 365.2425
	return time.Duration(days * float64(24*time.Hour))
}

func subPeriods(parent span, startLordIdx int) []span {
	total := parent.years
	var out []span
	t := parent.start
	idx := startLordIdx
	for i := 0; i < 9; i++ {
		frac := mahaYears[idx].Years / 120.0
		y := total * frac
		end := t.Add(yearsDuration(y))
		if i == 8 {
			end = parent.end
		}
		out = append(out, span{mahaYears[idx].Lord, t, end, y, idx})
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
