package festival

import "github.com/shrimlum/panchang/internal/anga"

// FromPanchangAngas builds DayAngas from anga package snapshots.
func FromPanchangAngas(t anga.Tithi, n anga.Nakshatra, y anga.Yoga, v anga.Vara, lunarMonth, solarMonth int) DayAngas {
	return DayAngas{
		TithiNumber:     t.Number,
		NakshatraNumber: n.Number,
		YogaNumber:      y.Number,
		LunarMonth:      lunarMonth,
		SolarMonth:      solarMonth,
		WeekdayIndex:    v.Index,
	}
}

// FromPanchang builds DayAngas including adhika from a lunar month snapshot.
func FromPanchang(t anga.Tithi, n anga.Nakshatra, y anga.Yoga, v anga.Vara, lunar anga.LunarMonth, solarMonth int) DayAngas {
	d := FromPanchangAngas(t, n, y, v, lunar.Number, solarMonth)
	d.Adhika = lunar.Adhika
	return d
}

// SolarMonthFromSun returns sidereal Sun sign number 1–12.
func SolarMonthFromSun(sunLon float64) int {
	n, _ := anga.SignFromLongitude(sunLon)
	return n
}
