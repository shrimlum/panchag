package festival

import "strings"

func calendarLooksStatic(days []DayContext) bool {
	if len(days) < 2 {
		return false
	}
	t0 := days[0].Sunrise.TithiNumber
	if t0 == 0 {
		return false
	}
	for _, d := range days[1:] {
		if d.Sunrise.TithiNumber != t0 {
			return false
		}
	}
	return true
}

func monthOK(t Timing, day DayAngas) bool {
	if t.MonthNumber == 0 {
		return true
	}
	mt := strings.ToLower(t.MonthType)
	switch mt {
	case "", "lunar_month":
		if day.LunarMonth == 0 {
			return false
		}
		return t.MonthNumber == day.LunarMonth
	case "solar_sidereal_month":
		if day.SolarMonth == 0 {
			return false
		}
		return t.MonthNumber == day.SolarMonth
	default:
		return false
	}
}

func adhikaOK(t Timing, day DayAngas) bool {
	if strings.EqualFold(t.AngaType, "sankranti") ||
		strings.EqualFold(t.MonthType, "solar_sidereal_month") {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(t.AdhikaMaasaHandling)) {
	case "nija_only":
		return !day.Adhika
	case "adhika_only":
		return day.Adhika
	default:
		return true
	}
}

func angaMatches(t Timing, day DayAngas) (bool, string) {
	switch strings.ToLower(t.AngaType) {
	case "tithi":
		if day.TithiNumber == t.AngaNumber {
			return true, "tithi"
		}
	case "nakshatra":
		if day.NakshatraNumber == t.AngaNumber {
			return true, "nakshatra"
		}
	case "yoga":
		if day.YogaNumber == t.AngaNumber {
			return true, "yoga"
		}
	case "day":
		if day.WeekdayIndex+1 == t.AngaNumber {
			return true, "weekday"
		}
	case "sankranti":
		if day.SankrantiInto != 0 && day.SankrantiInto == t.AngaNumber {
			return true, "sankranti"
		}
	}
	return false, ""
}
