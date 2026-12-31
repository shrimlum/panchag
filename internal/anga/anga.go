// Package anga computes the five angas of panchang from sidereal longitudes.
package anga

import (
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	tithiWidth     = 12.0         // degrees
	nakshatraWidth = 360.0 / 27.0 // 13°20'
	yogaWidth      = 360.0 / 27.0
	karanaWidth    = 6.0
)

// Tithi is a lunar day snapshot.
type Tithi struct {
	Number         int        `json:"number"`
	Name           string     `json:"name"`
	Paksha         string     `json:"paksha"`
	Elongation     float64    `json:"elongation_deg"`
	ElapsedPercent float64    `json:"elapsed_percent"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
}

// Nakshatra is a lunar mansion snapshot.
type Nakshatra struct {
	Number int        `json:"number"`
	Name   string     `json:"name"`
	Pada   int        `json:"pada"`
	Lord   string     `json:"lord"`
	EndsAt *time.Time `json:"ends_at,omitempty"`
}

// Yoga is a luni-solar yoga snapshot.
type Yoga struct {
	Number  int        `json:"number"`
	Name    string     `json:"name"`
	Quality string     `json:"quality"`
	EndsAt  *time.Time `json:"ends_at,omitempty"`
}

// Karana is a half-tithi snapshot.
type Karana struct {
	Number  int    `json:"number"`
	Name    string `json:"name"`
	Quality string `json:"quality"`
}

// Vara is weekday by sunrise.
type Vara struct {
	Sanskrit string `json:"sanskrit_name"`
	English  string `json:"english_name"`
	Lord     string `json:"lord_planet"`
	Index    int    `json:"index"`
}

// FromLongitudes computes angas at a sample instant from sidereal Sun/Moon longitudes.
func FromLongitudes(sunLon, moonLon float64) (Tithi, Nakshatra, Yoga, Karana) {
	sunLon = ephemeris.Norm360(sunLon)
	moonLon = ephemeris.Norm360(moonLon)

	elong := ephemeris.Norm360(moonLon - sunLon)
	tithiIdx := int(math.Floor(elong / tithiWidth)) // 0–29
	if tithiIdx >= 30 {
		tithiIdx = 29
	}
	paksha := "Shukla"
	if tithiIdx >= 15 {
		paksha = "Krishna"
	}
	tithiEndFrac := math.Mod(elong, tithiWidth) / tithiWidth
	t := Tithi{
		Number:         tithiIdx + 1,
		Name:           tithiNames[tithiIdx],
		Paksha:         paksha,
		Elongation:     elong,
		ElapsedPercent: 100 * tithiEndFrac,
	}

	nIdx := int(math.Floor(moonLon / nakshatraWidth))
	if nIdx >= 27 {
		nIdx = 26
	}
	within := math.Mod(moonLon, nakshatraWidth)
	pada := int(math.Floor(within/(nakshatraWidth/4))) + 1
	if pada > 4 {
		pada = 4
	}
	n := Nakshatra{
		Number: nIdx + 1,
		Name:   nakshatraNames[nIdx],
		Pada:   pada,
		Lord:   nakshatraLords[nIdx],
	}

	sum := ephemeris.Norm360(sunLon + moonLon)
	yIdx := int(math.Floor(sum / yogaWidth))
	if yIdx >= 27 {
		yIdx = 26
	}
	q := "neutral"
	switch yogaQuality[yIdx] {
	case 1:
		q = "auspicious"
	case -1:
		q = "inauspicious"
	}
	y := Yoga{Number: yIdx + 1, Name: yogaNames[yIdx], Quality: q}

	k := karanaFromElongation(elong)
	return t, n, y, k
}

func karanaFromElongation(elong float64) Karana {
	idx := int(math.Floor(elong / karanaWidth)) // 0–59 of 60 karanas (6° each)
	if idx < 0 {
		idx = 0
	}
	if idx > 59 {
		idx = 59
	}
	var name string
	var number int
	switch {
	case idx == 0:
		name, number = "Kimstughna", 11
	case idx >= 57:
		specials := []string{"Shakuni", "Chatushpada", "Naga"}
		name = specials[idx-57]
		number = 8 + (idx - 57)
	default:
		movable := []string{"Bava", "Balava", "Kaulava", "Taitila", "Gara", "Vanija", "Vishti"}
		name = movable[(idx-1)%7]
		number = ((idx - 1) % 7) + 1
	}
	quality := "auspicious"
	if name == "Vishti" || name == "Shakuni" || name == "Naga" || name == "Kimstughna" {
		quality = "inauspicious"
	}
	if name == "Taitila" || name == "Gara" {
		quality = "neutral"
	}
	return Karana{Number: number, Name: name, Quality: quality}
}

// VaraFromSunrise returns weekday ruled by the sunrise instant (in loc's zone).
func VaraFromSunrise(sunrise time.Time, tz string) (Vara, error) {
	loc, err := domain.LoadLocation(tz)
	if err != nil {
		return Vara{}, err
	}
	local := sunrise.In(loc)
	wd := local.Weekday()
	return varaFromWeekday(wd), nil
}

func varaFromWeekday(wd time.Weekday) Vara {
	names := [...]Vara{
		{Sanskrit: "Ravivar", English: "Sunday", Lord: "Sun", Index: 0},
		{Sanskrit: "Somavar", English: "Monday", Lord: "Moon", Index: 1},
		{Sanskrit: "Mangalvar", English: "Tuesday", Lord: "Mars", Index: 2},
		{Sanskrit: "Budhavar", English: "Wednesday", Lord: "Mercury", Index: 3},
		{Sanskrit: "Guruvar", English: "Thursday", Lord: "Jupiter", Index: 4},
		{Sanskrit: "Shukravar", English: "Friday", Lord: "Venus", Index: 5},
		{Sanskrit: "Shanivar", English: "Saturday", Lord: "Saturn", Index: 6},
	}
	return names[wd]
}
