package panchang

import (
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// DailyRequest is the input for a daily panchang.
type DailyRequest struct {
	Location domain.Location
	Date     time.Time // civil date (year/month/day used); location timezone applies
	Ayanamsa ephemeris.Ayanamsa
}

// PlanetView is JSON-friendly planetary data.
type PlanetView struct {
	Name       string  `json:"name"`
	Sign       string  `json:"sign"`
	SignNumber int     `json:"sign_number"`
	Degrees    int     `json:"degrees"`
	Minutes    int     `json:"minutes"`
	Seconds    int     `json:"seconds"`
	Longitude  float64 `json:"longitude"`
	Speed      float64 `json:"speed_per_day"`
	Retrograde bool    `json:"retrograde"`
}

// DailyResult is the complete daily panchang payload.
type DailyResult struct {
	Date          string               `json:"date"`
	Timezone      string               `json:"timezone"`
	Latitude      float64              `json:"latitude"`
	Longitude     float64              `json:"longitude"`
	Ayanamsa      string               `json:"ayanamsa"`
	Sunrise       time.Time            `json:"sunrise"`
	Sunset        time.Time            `json:"sunset"`
	SunriseLocal  string               `json:"sunrise_local,omitempty"`
	SunsetLocal   string               `json:"sunset_local,omitempty"`
	NextSunrise   time.Time            `json:"next_sunrise"`
	Moonrise      *time.Time           `json:"moonrise,omitempty"`
	Moonset       *time.Time           `json:"moonset,omitempty"`
	MoonriseLocal string               `json:"moonrise_local,omitempty"`
	MoonsetLocal  string               `json:"moonset_local,omitempty"`
	Tithi         anga.Tithi           `json:"tithi"`
	Nakshatra     anga.Nakshatra       `json:"nakshatra"`
	Yoga          anga.Yoga            `json:"yoga"`
	Karana        anga.Karana          `json:"karana"`
	Karanas       []anga.KaranaPeriod  `json:"karanas,omitempty"`
	Vara          anga.Vara            `json:"vara"`
	LunarMonth    anga.LunarMonth      `json:"lunar_month"`
	SolarMonth    sankranti.SauraMonth `json:"solar_month"`
	NextSankranti *sankranti.Ingress   `json:"next_sankranti,omitempty"`
	Planets       []PlanetView         `json:"planets"`
	Muhurtas      []muhurta.Window     `json:"muhurtas"`
	Yogas         []muhurta.YogaWindow `json:"yogas"`
	DayFlags      []muhurta.DayFlag    `json:"day_flags"`
}
