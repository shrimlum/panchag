package festival

import "strings"

// Traditional amanta Ekadashi names (1=Chaitra … 12=Phalguna).
// Shravana and Pausha Shukla are both Putrada; Shravana is labeled distinctly.
var shuklaEkadashiByMonth = [13]string{
	"", // 0 unused
	"Kamada Ekadashi",
	"Mohini Ekadashi",
	"Nirjala Ekadashi",
	"Devshayani Ekadashi",
	"Shravana Putrada Ekadashi",
	"Parsva Ekadashi",
	"Papankusha Ekadashi",
	"Devutthana Ekadashi",
	"Mokshada Ekadashi",
	"Putrada Ekadashi",
	"Jaya Ekadashi",
	"Amalaki Ekadashi",
}

var krishnaEkadashiByMonth = [13]string{
	"", // 0 unused
	"Papamochani Ekadashi",
	"Varuthini Ekadashi",
	"Apara Ekadashi",
	"Yogini Ekadashi",
	"Kamika Ekadashi",
	"Aja Ekadashi",
	"Indira Ekadashi",
	"Rama Ekadashi",
	"Utpanna Ekadashi",
	"Saphala Ekadashi",
	"Shattila Ekadashi",
	"Vijaya Ekadashi",
}

// traditionalEkadashiName renames monthly Shukla/Krishna Ekadashi rows using the
// civil day's amanta lunar month. Falls back to the catalog DisplayName when the
// month is unknown.
func traditionalEkadashiName(ruleID string, lunarMonth int, adhika bool, fallback string) string {
	vaishnava := strings.HasSuffix(ruleID, "-vaishnava")
	base := strings.TrimSuffix(ruleID, "-vaishnava")
	var name string
	switch base {
	case "ekadashi-shukla":
		if adhika {
			name = "Padmini Ekadashi"
		} else if lunarMonth >= 1 && lunarMonth <= 12 {
			name = shuklaEkadashiByMonth[lunarMonth]
		}
	case "ekadashi-krishna":
		if adhika {
			name = "Parama Ekadashi"
		} else if lunarMonth >= 1 && lunarMonth <= 12 {
			name = krishnaEkadashiByMonth[lunarMonth]
		}
	default:
		return fallback
	}
	if name == "" {
		return fallback
	}
	if vaishnava {
		return name + " (Vaishnava)"
	}
	return name
}

func matchName(r Rule, sample DayAngas) string {
	fallback := r.DisplayName()
	if named := traditionalEkadashiName(r.ID, sample.LunarMonth, sample.Adhika, fallback); named != fallback {
		return named
	}
	return monthlyLunarDayName(r.ID, sample.LunarMonth, sample.Adhika, fallback)
}
