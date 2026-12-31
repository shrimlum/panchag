package festival

import (
	"strings"
	"unicode"
)

func isSunriseKaala(kaala string) bool {
	switch normalizeKaala(kaala) {
	case "", "suryodaya", "udaya", "सूर्योदयः", "सूर्योदय":
		return true
	case "nishita", "nishithah", "निशीथः", "निशीथ",
		"arunodaya", "अरुणोदयः", "अरुणोदय",
		"pradosha", "pradosh", "प्रदोषः", "प्रदोष",
		"madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न",
		"aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return false
	default:
		return true // unknown → sunrise
	}
}

func isDaytimeKaala(kaala string) bool {
	switch normalizeKaala(kaala) {
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न",
		"aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return true
	default:
		return false
	}
}

func sampleForKaala(kaala string, ctx DayContext) DayAngas {
	switch normalizeKaala(kaala) {
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		if ctx.Nishita.TithiNumber != 0 || ctx.Nishita.NakshatraNumber != 0 {
			return ctx.Nishita
		}
		return ctx.Sunrise
	case "arunodaya", "अरुणोदयः", "अरुणोदय":
		if ctx.Arunodaya.TithiNumber != 0 || ctx.Arunodaya.NakshatraNumber != 0 {
			return ctx.Arunodaya
		}
		return ctx.Sunrise
	case "pradosha", "pradosh", "प्रदोषः", "प्रदोष":
		if ctx.Pradosh.TithiNumber != 0 || ctx.Pradosh.NakshatraNumber != 0 {
			return ctx.Pradosh
		}
		return ctx.Sunrise
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न":
		if ctx.Madhyahna.TithiNumber != 0 || ctx.Madhyahna.NakshatraNumber != 0 {
			return ctx.Madhyahna
		}
		return ctx.Sunrise
	case "aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		if ctx.Aparahna.TithiNumber != 0 || ctx.Aparahna.NakshatraNumber != 0 {
			return ctx.Aparahna
		}
		return ctx.Sunrise
	default:
		return ctx.Sunrise
	}
}

func prevSampleForKaala(kaala string, ctx DayContext) DayAngas {
	switch normalizeKaala(kaala) {
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		return ctx.PrevNishita
	case "pradosha", "pradosh", "प्रदोषः", "प्रदोष":
		return ctx.PrevPradosh
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न":
		return ctx.PrevMadhyahna
	case "aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return ctx.PrevAparahna
	default:
		return ctx.PrevSunrise
	}
}

func nextSampleForKaala(kaala string, ctx DayContext) DayAngas {
	switch normalizeKaala(kaala) {
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		return ctx.NextNishita
	case "pradosha", "pradosh", "प्रदोषः", "प्रदोष":
		return ctx.NextPradosh
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न":
		return ctx.NextMadhyahna
	case "aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return ctx.NextAparahna
	default:
		return ctx.NextSunrise
	}
}

func normalizeKaala(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
