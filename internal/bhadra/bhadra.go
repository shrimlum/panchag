// Package bhadra splits Vishti (Bhadra) karana into Mukha and Punchha windows.
package bhadra

import (
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

// Pair identifies which classical Vishti tithi-pair table to use.
// Vishti occupies the first half of four Shukla tithis and the second half of
// four Krishna tithis; Mukha/Punchha sit in different quarters per pair.
type Pair int

const (
	// PairShukla4Krishna14: Mukha in Q1, Punchha in Q4.
	PairShukla4Krishna14 Pair = iota
	// PairShukla8Krishna10: Punchha in Q1, Mukha in Q2.
	PairShukla8Krishna10
	// PairShukla11Krishna7: Punchha in Q2, Mukha in Q3.
	PairShukla11Krishna7
	// PairShuklaPurnimaKrishna3: Punchha in Q3, Mukha in Q4 (Holika / Purnima).
	PairShuklaPurnimaKrishna3
)

// Parts are the Mukha (mouth) and Punchha (tail) sub-windows of one Vishti span.
type Parts struct {
	Punchha domain.Interval
	Mukha   domain.Interval
}

// Split maps a Vishti interval into Punchha and Mukha using the classical
// 30-ghati / 4-quarter table scaled to the actual Vishti duration D.
//
// For Shukla Purnima (PairShuklaPurnimaKrishna3):
//
//	Punchha = [start+0.65D, start+0.75D)  // last 3/7.5 of Q3
//	Mukha   = [start+0.75D, start+11D/12) // first 5/7.5 of Q4
func Split(vishtiStart, vishtiEnd time.Time, pair Pair) (Parts, error) {
	if !vishtiEnd.After(vishtiStart) {
		return Parts{}, fmt.Errorf("bhadra: empty Vishti interval")
	}
	d := vishtiEnd.Sub(vishtiStart)
	q := d / 4
	// Classical quarter is 7.5 ghatis: Punchha 3/7.5 = 2/5 of Q; Mukha 5/7.5 = 2/3 of Q.
	punchhaLen := q * 2 / 5
	mukhaLen := q * 2 / 3

	var punchhaStart, mukhaStart time.Time
	switch pair {
	case PairShukla4Krishna14:
		mukhaStart = vishtiStart
		punchhaStart = vishtiEnd.Add(-punchhaLen)
	case PairShukla8Krishna10:
		punchhaStart = vishtiStart.Add(q - punchhaLen)
		mukhaStart = vishtiStart.Add(q)
	case PairShukla11Krishna7:
		punchhaStart = vishtiStart.Add(2*q - punchhaLen)
		mukhaStart = vishtiStart.Add(2 * q)
	case PairShuklaPurnimaKrishna3:
		punchhaStart = vishtiStart.Add(d * 65 / 100) // 0.65D
		mukhaStart = vishtiStart.Add(3 * q)          // 0.75D
	default:
		return Parts{}, fmt.Errorf("bhadra: unknown pair %d", pair)
	}

	punchhaEnd := punchhaStart.Add(punchhaLen)
	mukhaEnd := mukhaStart.Add(mukhaLen)
	if punchhaEnd.After(vishtiEnd) {
		punchhaEnd = vishtiEnd
	}
	if mukhaEnd.After(vishtiEnd) {
		mukhaEnd = vishtiEnd
	}
	return Parts{
		Punchha: domain.Interval{Start: punchhaStart, End: punchhaEnd},
		Mukha:   domain.Interval{Start: mukhaStart, End: mukhaEnd},
	}, nil
}
