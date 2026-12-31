// Package shadbala computes BPHS/BPS-grade six-fold planetary strength (Shadbala)
// and Bhava Bala in virupas (60 virupas = 1 rupa).
package shadbala

import (
	"math"
	"time"
)

const virupaPerRupa = 60.0

// ToRupa converts virupas to rupas.
func ToRupa(v float64) float64 { return v / virupaPerRupa }

// ClampVirupa clamps to [0, 60].
func ClampVirupa(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 60 {
		return 60
	}
	return v
}

func norm360(x float64) float64 {
	x = math.Mod(x, 360)
	if x < 0 {
		x += 360
	}
	return x
}

func shortestArc(a, b float64) float64 {
	d := math.Abs(norm360(a) - norm360(b))
	if d > 180 {
		d = 360 - d
	}
	return d
}

// SthanaParts is positional strength breakdown (virupas).
type SthanaParts struct {
	Uccha        float64 `json:"uccha"`
	Saptavargaja float64 `json:"saptavargaja"`
	Ojhayugma    float64 `json:"ojhayugma"`
	Kendradi     float64 `json:"kendradi"`
	Drekkana     float64 `json:"drekkana"`
	Total        float64 `json:"total"`
}

// DigParts is directional strength (virupas).
type DigParts struct {
	Total float64 `json:"total"`
}

// KalaParts is temporal strength breakdown (virupas).
type KalaParts struct {
	Natonnata float64 `json:"natonnata"`
	Paksha    float64 `json:"paksha"`
	Tribhaga  float64 `json:"tribhaga"`
	Abda      float64 `json:"abda"`
	Masa      float64 `json:"masa"`
	Vara      float64 `json:"vara"`
	Hora      float64 `json:"hora"`
	Ayana     float64 `json:"ayana"`
	Yuddha    float64 `json:"yuddha"`
	Total     float64 `json:"total"`
}

// CheshtaParts is motional strength (virupas).
type CheshtaParts struct {
	Total float64 `json:"total"`
}

// DrikParts is aspectual strength (virupas; may be negative).
type DrikParts struct {
	Total float64 `json:"total"`
}

// Components is the six balas for one graha.
// Top-level fields are virupas; TotalVirupa / TotalRupa summarize.
type Components struct {
	Sthana     float64     `json:"sthana"`
	Dig        float64     `json:"dig"`
	Kala       float64     `json:"kala"`
	Cheshta    float64     `json:"cheshta"`
	Naisargika float64     `json:"naisargika"`
	Drik       float64     `json:"drik"`
	Total      float64     `json:"total"` // virupas (Shadbala pinda)
	TotalRupa  float64     `json:"total_rupa"`
	SthanaParts SthanaParts `json:"sthana_parts"`
	DigParts    DigParts    `json:"dig_parts"`
	KalaParts   KalaParts   `json:"kala_parts"`
	CheshtaParts CheshtaParts `json:"cheshta_parts"`
	DrikParts   DrikParts   `json:"drik_parts"`
}

// PlanetStrength is shadbala for one body.
type PlanetStrength struct {
	Planet         string     `json:"planet"`
	Components     Components `json:"components"`
	RequiredRupa   float64    `json:"required_rupas"`
	RequiredVirupa float64    `json:"required_virupa"`
	IsStrong       bool       `json:"is_strong"`
}

// BhavaParts is house strength breakdown (virupas).
type BhavaParts struct {
	Dig        float64 `json:"dig"`
	Lord       float64 `json:"lord"`
	Occupants  float64 `json:"occupants"`
	Aspects    float64 `json:"aspects"`
	Seershodaya float64 `json:"seershodaya"`
	Total      float64 `json:"total"`
	TotalRupa  float64 `json:"total_rupa"`
}

// BhavaStrength is Bhava Bala for one house.
type BhavaStrength struct {
	House int        `json:"house"`
	Parts BhavaParts `json:"parts"`
}

// Result is chart-level shadbala + bhava bala.
type Result struct {
	BirthTime time.Time        `json:"birth_time"`
	LagnaSign string           `json:"lagna_sign"`
	IsDay     bool             `json:"is_day_birth"`
	Planets   []PlanetStrength `json:"planets"`
	Bhavas    []BhavaStrength  `json:"bhavas"`
	Note      string           `json:"note"`
}
