package rashifal

import (
	"fmt"
	"strings"
)

// topicBlurb builds a practical EN/NE line; includes planet/house drivers when present.
func topicBlurb(id string, status TopicStatus, drivers []string) (en, ne string) {
	baseEN, baseNE := topicAdvice(id, status)
	whyEN, whyNE := driverWhy(drivers)
	if whyEN == "" {
		return baseEN, baseNE
	}
	return baseEN + " " + whyEN, baseNE + " " + whyNE
}

func topicAdvice(id string, status TopicStatus) (en, ne string) {
	switch status {
	case TopicPositive:
		switch id {
		case "health":
			return "Body energy and recovery look supported — good time for routines and rest.",
				"शारीरिक ऊर्जा र स्वास्थ्यमा सहयोग मिल्ने अवधि — नियमित दिनचर्या र आराम राम्रो।"
		case "finance":
			return "Income and savings get a lift — favor steady earning over gambles.",
				"आम्दानी र बचततर्फ अनुकूल — जोखिमभन्दा स्थिर कमाइ राम्रो।"
		case "family":
			return "Home and family matters ease — a good window for shared plans.",
				"घरपरिवारका काम सजिलो हुने — साझा योजनाका लागि राम्रो समय।"
		case "love":
			return "Romance and close bonds look warmer — lean into honest talk.",
				"प्रेम र नजिकका सम्बन्धमा न्यानोपन — खुला कुराकानी राम्रो।"
		case "career":
			return "Career, status, and long plans get support — progress work goals.",
				"व्यवसाय, प्रतिष्ठा र दीर्घ योजनामा सहयोग — कामका लक्ष्य अगाडि बढाउनुहोस्।"
		}
	case TopicCautious:
		switch id {
		case "health":
			return "Watch stress and overwork — protect sleep and avoid strain.",
				"तनाव र अत्यधिक कामप्रति सावधान — निद्रा जोगाउनुहोस्, थकानबाट बच्नुहोस्।"
		case "finance":
			return "Keep spending tight — pause big purchases and risky bets.",
				"खर्च कस्नुहोस् — ठूला किनमेल र जोखिमपूर्ण लगानी रोकौं।"
		case "family":
			return "Handle family talks with patience — avoid forcing decisions.",
				"परिवारका कुरामा धैर्य राख्नुहोस् — जबरजस्ती निर्णय नगर्नुहोस्।"
		case "love":
			return "Take relationships slowly — cool off before big commitments.",
				"सम्बन्धमा बिस्तारै अघि बढ्नुहोस् — ठूला वाचाअघि शान्त हुनुहोस्।"
		case "career":
			return "Hold off big job or business leaps — steady the current path first.",
				"ठूला जागिर वा व्यवसाय छलाङ रोकौं — पहिले हालको बाटो स्थिर बनाउनुहोस्।"
		}
	default:
		switch id {
		case "health":
			return "Health stays ordinary this period — keep usual care, no special push or drag.",
				"स्वास्थ्य सामान्य नै रहन्छ — नियमित हेरचाह जारी राख्नुहोस्।"
		case "finance":
			return "Money flow stays ordinary — stick to budget; no standout boost or squeeze.",
				"पैसाको प्रवाह सामान्य — बजेटमा रहनुहोस्; खास उतारचढाव छैन।"
		case "family":
			return "Family life stays steady — routine home matters, nothing marked.",
				"पारिवारिक जीवन स्थिर — घरायसी काम सामान्य, खास संकेत छैन।"
		case "love":
			return "Love life stays quiet — neither a strong lift nor a clear warning.",
				"प्रेम जीवन शान्त — न त बलियो उभार, न स्पष्ट चेतावनी।"
		case "career":
			return "Career stays steady — no standout push or drag on work and status.",
				"व्यवसाय स्थिर रहन्छ — काम र प्रतिष्ठामा खास उभार वा दबाब छैन।"
		}
	}
	return "No strong signal.", "बलियो संकेत छैन।"
}

func driverWhy(drivers []string) (en, ne string) {
	if len(drivers) == 0 {
		return "", ""
	}
	var enParts, neParts []string
	for _, d := range drivers {
		e, n := driverPhrase(d)
		if e == "" {
			continue
		}
		enParts = append(enParts, e)
		neParts = append(neParts, n)
	}
	if len(enParts) == 0 {
		return "", ""
	}
	return "Why: " + strings.Join(enParts, "; ") + ".", "कारण: " + strings.Join(neParts, "; ") + "।"
}

func driverPhrase(d string) (en, ne string) {
	switch {
	case d == "chandra_balam":
		return "Moon strength (Chandra balam)", "चन्द्र बल"
	case strings.HasPrefix(d, "jupiter_"):
		h := strings.TrimPrefix(d, "jupiter_")
		return fmt.Sprintf("Jupiter in the %s", ordinal(h)), fmt.Sprintf("%s औं भावमा गुरु", h)
	case strings.HasPrefix(d, "saturn_"):
		h := strings.TrimPrefix(d, "saturn_")
		return fmt.Sprintf("Saturn in the %s", ordinal(h)), fmt.Sprintf("%s औं भावमा शनि", h)
	case strings.HasPrefix(d, "rahu_"):
		h := strings.TrimPrefix(d, "rahu_")
		return fmt.Sprintf("Rahu in the %s", ordinal(h)), fmt.Sprintf("%s औं भावमा राहु", h)
	default:
		return "", ""
	}
}
