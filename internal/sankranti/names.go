package sankranti

// Sidereal rashi / Nepali saura month names (1=Mesha/Baisakh … 12=Meena/Chait).
var (
	rashiEN = [...]string{
		"", "Mesha", "Vrishabha", "Mithuna", "Karka", "Simha", "Kanya",
		"Tula", "Vrischika", "Dhanu", "Makara", "Kumbha", "Meena",
	}
	rashiSA = [...]string{
		"", "मेष", "वृषभ", "मिथुन", "कर्क", "सिंह", "कन्या",
		"तुला", "वृश्चिक", "धनु", "मकर", "कुम्भ", "मीन",
	}
	monthEN = [...]string{
		"", "Baisakh", "Jestha", "Ashadh", "Shrawan", "Bhadra", "Ashwin",
		"Kartik", "Mangsir", "Poush", "Magh", "Falgun", "Chaitra",
	}
	monthNP = [...]string{
		"", "बैशाख", "जेष्ठ", "आषाढ", "श्रावण", "भाद्र", "आश्विन",
		"कार्तिक", "मंसिर", "पौष", "माघ", "फाल्गुन", "चैत्र",
	}
)

// RashiNameNE returns the Devanagari rashi name for sign 1–12.
func RashiNameNE(n int) string {
	if n < 1 || n > 12 {
		return ""
	}
	return rashiSA[n]
}

// RashiNameEN returns the Sanskrit-style English rashi name for sign 1–12.
func RashiNameEN(n int) string {
	if n < 1 || n > 12 {
		return ""
	}
	return rashiEN[n]
}

// MonthNameEN returns the saura month English name for sign 1–12.
func MonthNameEN(n int) string {
	if n < 1 || n > 12 {
		return ""
	}
	return monthEN[n]
}

// MonthNameNP returns the Nepali saura month name for sign 1–12.
func MonthNameNP(n int) string {
	if n < 1 || n > 12 {
		return ""
	}
	return monthNP[n]
}

// CommonNames returns display aliases for the sankranti into the given sign (1–12).
func CommonNames(intoSign int) []string {
	switch intoSign {
	case 1:
		return []string{"Mesha Sankranti", "Baisakh Sankranti", "Naya Barsha"}
	case 4:
		return []string{"Karka Sankranti", "Saune Sankranti"}
	case 10:
		return []string{"Maghe Sankranti", "Makar Sankranti", "Makara Sankranti"}
	default:
		if intoSign < 1 || intoSign > 12 {
			return nil
		}
		return []string{rashiEN[intoSign] + " Sankranti"}
	}
}

// PrimaryName is the preferred label (Nepali-first for Maghe/Saune/Baisakh).
func PrimaryName(intoSign int) string {
	names := CommonNames(intoSign)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}
