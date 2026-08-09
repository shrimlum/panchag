// Package dignity classifies planetary dignity from sign placement.
package dignity

import "github.com/shrimlum/panchang/internal/ephemeris"

// Type is a dignity classification.
type Type string

const (
	Exalted     Type = "exalted"
	Debilitated Type = "debilitated"
	Own         Type = "own"
	Friendly    Type = "friendly"
	Enemy       Type = "enemy"
	Neutral     Type = "neutral"
)

// Sign numbers 1–12 (Aries=1 … Pisces=12).
var (
	exaltation = map[ephemeris.Body]int{
		ephemeris.Sun: 1, ephemeris.Moon: 2, ephemeris.Mars: 10,
		ephemeris.Mercury: 6, ephemeris.Jupiter: 4, ephemeris.Venus: 12,
		ephemeris.Saturn: 7, ephemeris.Rahu: 3, ephemeris.Ketu: 9,
	}
	debilitation = map[ephemeris.Body]int{
		ephemeris.Sun: 7, ephemeris.Moon: 8, ephemeris.Mars: 4,
		ephemeris.Mercury: 12, ephemeris.Jupiter: 10, ephemeris.Venus: 6,
		ephemeris.Saturn: 1, ephemeris.Rahu: 9, ephemeris.Ketu: 3,
	}
	ownSigns = map[ephemeris.Body][]int{
		ephemeris.Sun: {5}, ephemeris.Moon: {4},
		ephemeris.Mars: {1, 8}, ephemeris.Mercury: {3, 6},
		ephemeris.Jupiter: {9, 12}, ephemeris.Venus: {2, 7},
		ephemeris.Saturn: {10, 11},
	}
	// Natural friendships (simplified classical set).
	friends = map[ephemeris.Body][]int{
		ephemeris.Sun:     {1, 4, 5, 9, 10, 11}, // friends' signs (Mars, Moon, Jupiter owned)
		ephemeris.Moon:    {2, 3, 4, 5, 6},
		ephemeris.Mars:    {1, 4, 5, 8, 9, 12},
		ephemeris.Mercury: {2, 3, 6, 7},
		ephemeris.Jupiter: {1, 4, 5, 8, 9, 12},
		ephemeris.Venus:   {2, 3, 6, 7, 10, 11},
		ephemeris.Saturn:  {2, 3, 6, 7, 10, 11},
	}
)

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// Of returns dignity for a body in sign 1–12.
func Of(body ephemeris.Body, sign int) Type {
	if sign < 1 || sign > 12 {
		return Neutral
	}
	if exaltation[body] == sign {
		return Exalted
	}
	if debilitation[body] == sign {
		return Debilitated
	}
	if contains(ownSigns[body], sign) {
		return Own
	}
	if contains(friends[body], sign) {
		return Friendly
	}
	// Nodes: only exalt/debil defined above
	if body == ephemeris.Rahu || body == ephemeris.Ketu {
		return Neutral
	}
	return Enemy
}

// StrengthScore is a simple 1–10 scale for API convenience.
func StrengthScore(d Type) float64 {
	switch d {
	case Exalted:
		return 10
	case Own:
		return 8
	case Friendly:
		return 6.5
	case Neutral:
		return 5
	case Enemy:
		return 3.5
	case Debilitated:
		return 1
	default:
		return 5
	}
}
