// Package sankranti finds nirayana Sun ingresses and saura (solar) months.
// Non-Makara festival days use the ingress civil date; Makara uses Drik’s sunset rule
// (daytime → that day; after sunset → next sunrise).
package sankranti

import (
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	schemeNirayanaBS = "nirayana_bs_saura"
	coarseStep       = 6 * time.Hour
	searchHorizon    = 40 * 24 * time.Hour
)

// Ingress is a precise Sun sign entry (sankranti moment).
type Ingress struct {
	Time        time.Time `json:"time"`
	IntoSign    int       `json:"into_sign"` // 1–12 Mesha…Meena
	FromSign    int       `json:"from_sign"`
	Rashi       string    `json:"rashi"`
	RashiSA     string    `json:"rashi_sa"`
	NameNP      string    `json:"name_np"`
	NameEN      string    `json:"name_en"`
	PrimaryName string    `json:"primary_name"`
	CommonNames []string  `json:"common_names,omitempty"`
	Longitude   float64   `json:"longitude"`
}

// SauraMonth is the solar month for a civil day, defined by its opening sankranti.
type SauraMonth struct {
	Number         int     `json:"number"`
	Rashi          string  `json:"rashi"`
	RashiSA        string  `json:"rashi_sa"`
	NameEN         string  `json:"name_en"`
	NameNP         string  `json:"name_np"`
	Day            int     `json:"day"`
	IsSankrantiDay bool    `json:"is_sankranti_day"`
	Sankranti      Ingress `json:"sankranti"`
	Scheme         string  `json:"scheme"`
}

// DayInfo is solar-month context for one civil panchang day.
type DayInfo struct {
	SolarMonth    SauraMonth `json:"solar_month"`
	NextSankranti *Ingress   `json:"next_sankranti,omitempty"`
}

// Service computes sankranti from an Ephemeris port.
type Service struct {
	Eph ephemeris.Ephemeris
}

// DayWindows holds local rise/set for observance checks.
type DayWindows struct {
	Sunrise     time.Time
	Sunset      time.Time
	NextSunrise time.Time
	PrevSunset  time.Time
}
