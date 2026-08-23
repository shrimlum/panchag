package electional

import (
	"github.com/shrimlum/panchang/internal/panchang"
)

// DaySnapshot holds sunrise angas used for calendar gates.
type DaySnapshot struct {
	Tithi      int
	Nakshatra  int
	LunarMonth int
	Adhika     bool
	Panchak    bool
}

// DaySnapshotFromPanchang extracts gate inputs from a panchang daily result.
func DaySnapshotFromPanchang(p *panchang.DailyResult) DaySnapshot {
	if p == nil {
		return DaySnapshot{}
	}
	snap := DaySnapshot{
		Tithi:      p.Tithi.Number,
		Nakshatra:  p.Nakshatra.Number,
		LunarMonth: p.LunarMonth.Number,
		Adhika:     p.LunarMonth.Adhika,
	}
	for _, f := range p.DayFlags {
		if f.Name == "Panchak" && f.Active {
			snap.Panchak = true
		}
	}
	return snap
}
