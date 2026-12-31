package electional

import (
	"time"

	"github.com/shrimlum/panchang/internal/panchang"
)

// DaySnapshot holds sunrise angas used for calendar gates.
type DaySnapshot struct {
	Tithi         int
	Nakshatra     int
	LunarMonth    int
	Paksha        string
	YogaNumber    int
	YogaQuality   string
	KaranaName    string
	Adhika        bool
	Panchak       bool
	Weekday       time.Weekday
	ShukraCombust bool
	GuruCombust   bool
	Chaturmas     bool
	PitruPaksha   bool
	EclipseSutak  bool
	Sunrise       time.Time
	NextSunrise   time.Time
}

// DaySnapshotFromPanchang extracts gate inputs from a panchang daily result.
func DaySnapshotFromPanchang(p *panchang.DailyResult) DaySnapshot {
	if p == nil {
		return DaySnapshot{}
	}
	snap := DaySnapshot{
		Tithi:       p.Tithi.Number,
		Nakshatra:   p.Nakshatra.Number,
		LunarMonth:  p.LunarMonth.Number,
		Paksha:      p.Tithi.Paksha,
		YogaNumber:  p.Yoga.Number,
		YogaQuality: p.Yoga.Quality,
		KaranaName:  p.Karana.Name,
		Adhika:      p.LunarMonth.Adhika,
		Sunrise:     p.Sunrise,
		NextSunrise: p.NextSunrise,
	}
	if snap.Paksha == "" && snap.Tithi > 15 {
		snap.Paksha = "Krishna"
	} else if snap.Paksha == "" && snap.Tithi > 0 {
		snap.Paksha = "Shukla"
	}
	if p.Vara.Index >= 0 && p.Vara.Index <= 6 {
		snap.Weekday = time.Weekday(p.Vara.Index)
	}
	for _, f := range p.DayFlags {
		if f.Name == "Panchak" && f.Active {
			snap.Panchak = true
		}
	}
	snap.PitruPaksha = InPitruPaksha(snap)
	return snap
}
