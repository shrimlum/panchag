package anga

import "time"

// TithiByNumber returns display fields for tithi 1–30.
func TithiByNumber(n int) Tithi {
	if n < 1 || n > 30 {
		return Tithi{Number: n}
	}
	idx := n - 1
	paksha := "Shukla"
	if idx >= 15 {
		paksha = "Krishna"
	}
	return Tithi{Number: n, Name: tithiNames[idx], Paksha: paksha}
}

// NakshatraByNumber returns display fields for nakshatra 1–27.
func NakshatraByNumber(n int) Nakshatra {
	if n < 1 || n > 27 {
		return Nakshatra{Number: n}
	}
	idx := n - 1
	return Nakshatra{
		Number: n,
		Name:   nakshatraNames[idx],
		Lord:   nakshatraLords[idx],
	}
}

// YogaByNumber returns display fields for yoga 1–27.
func YogaByNumber(n int) Yoga {
	if n < 1 || n > 27 {
		return Yoga{Number: n}
	}
	idx := n - 1
	q := "neutral"
	switch yogaQuality[idx] {
	case 1:
		q = "auspicious"
	case -1:
		q = "inauspicious"
	}
	return Yoga{Number: n, Name: yogaNames[idx], Quality: q}
}

// VaraByIndex returns weekday metadata for 0=Sunday … 6=Saturday.
func VaraByIndex(i int) Vara {
	if i < 0 || i > 6 {
		return Vara{Index: i}
	}
	return varaFromWeekday(time.Weekday(i))
}

// KaranaByNumber returns karana display for movable/special numbers used in panchang.
func KaranaByNumber(number int, name, quality string) Karana {
	if name != "" {
		return Karana{Number: number, Name: name, Quality: quality}
	}
	// Reconstruct from elongation-free number only when name unknown.
	for elong := 0.0; elong < 360; elong += karanaWidth {
		k := karanaFromElongation(elong)
		if k.Number == number {
			return k
		}
	}
	return Karana{Number: number, Quality: quality}
}

// LunarMonthByNumber returns lunar month display for amanta number 1–12.
func LunarMonthByNumber(n int, adhika bool, purnimanta int) LunarMonth {
	if n < 1 || n > 12 {
		return LunarMonth{Number: n, Adhika: adhika}
	}
	lm := LunarMonth{
		Number: n,
		Name:   lunarMonthNames[n],
		Scheme: SchemeAmanta,
		Adhika: adhika,
	}
	if purnimanta >= 1 && purnimanta <= 12 {
		lm.PurnimantaNumber = purnimanta
		lm.PurnimantaName = lunarMonthNames[purnimanta]
	}
	return lm
}
