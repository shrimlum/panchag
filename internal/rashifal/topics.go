package rashifal

import "sort"

// TopicStatus is the life-area card status for a Drik-aligned topic.
type TopicStatus string

const (
	TopicPositive TopicStatus = "positive"
	TopicCautious TopicStatus = "cautious"
	TopicNeutral  TopicStatus = "neutral"
)

// Topic is one fixed life-area card (health, finance, family, love, career).
type Topic struct {
	ID      string      `json:"id"`
	LabelEN string      `json:"label_en"`
	LabelNE string      `json:"label_ne"`
	Status  TopicStatus `json:"status"`
	Houses  []int       `json:"houses"`
	Drivers []string    `json:"drivers,omitempty"`
	BlurbEN string      `json:"blurb_en"`
	BlurbNE string      `json:"blurb_ne"`
}

type topicDef struct {
	ID      string
	LabelEN string
	LabelNE string
	Houses  []int
}

var topicCatalog = []topicDef{
	{ID: "health", LabelEN: "Health", LabelNE: "स्वास्थ्य", Houses: []int{1, 6, 8}},
	{ID: "finance", LabelEN: "Finance", LabelNE: "वित्त", Houses: []int{2, 11, 12}},
	{ID: "family", LabelEN: "Family", LabelNE: "परिवार", Houses: []int{2, 4}},
	{ID: "love", LabelEN: "Love", LabelNE: "प्रेम", Houses: []int{5, 7}},
	{ID: "career", LabelEN: "Career", LabelNE: "करियर", Houses: []int{9, 10}},
}

// BuildTopics always returns the five life-area cards derived from sector hits.
func BuildTopics(sec Sectors) []Topic {
	out := make([]Topic, 0, len(topicCatalog))
	for _, def := range topicCatalog {
		pos, caut := hitsForHouses(sec, def.Houses)
		status := TopicNeutral
		var drivers []string
		switch {
		case len(caut) > 0:
			status = TopicCautious
			drivers = reasonsFrom(caut)
		case len(pos) > 0:
			status = TopicPositive
			drivers = reasonsFrom(pos)
		}
		sort.Strings(drivers)
		blurbEN, blurbNE := topicBlurb(def.ID, status)
		out = append(out, Topic{
			ID: def.ID, LabelEN: def.LabelEN, LabelNE: def.LabelNE,
			Status: status, Houses: append([]int(nil), def.Houses...),
			Drivers: drivers, BlurbEN: blurbEN, BlurbNE: blurbNE,
		})
	}
	return out
}

func hitsForHouses(sec Sectors, houses []int) (pos, caut []SectorHit) {
	set := map[int]bool{}
	for _, h := range houses {
		set[h] = true
	}
	for _, h := range sec.Positive {
		if set[h.House] {
			pos = append(pos, h)
		}
	}
	for _, h := range sec.Cautious {
		if set[h.House] {
			caut = append(caut, h)
		}
	}
	return pos, caut
}

func reasonsFrom(hits []SectorHit) []string {
	seen := map[string]bool{}
	var out []string
	for _, h := range hits {
		if h.Reason == "" || seen[h.Reason] {
			continue
		}
		seen[h.Reason] = true
		out = append(out, h.Reason)
	}
	return out
}

func topicBlurb(id string, status TopicStatus) (en, ne string) {
	switch status {
	case TopicPositive:
		switch id {
		case "health":
			return "Supportive indications for self and vitality.", "आत्म र ऊर्जातर्फ सहयोगी संकेत।"
		case "finance":
			return "Favorable indications for wealth and gains.", "धन र लाभतर्फ अनुकूल संकेत।"
		case "family":
			return "Supportive indications for family and home.", "परिवार र घरतर्फ सहयोगी संकेत।"
		case "love":
			return "Favorable indications for romance and partnerships.", "प्रेम र साझेदारीतर्फ अनुकूल संकेत।"
		case "career":
			return "Supportive indications for career and fortune.", "करियर र भाग्यतर्फ सहयोगी संकेत।"
		}
	case TopicCautious:
		switch id {
		case "health":
			return "Stay mindful of stress, vitality, and sudden setbacks.", "तनाव, ऊर्जा र अचानक बाधाप्रति सावधान रहनुहोस्।"
		case "finance":
			return "Be careful with expenses, savings, and sudden losses.", "खर्च, बचत र अचानक नोक्सानीप्रति सावधान रहनुहोस्।"
		case "family":
			return "Stay measured around family and home matters.", "परिवार र घरका विषयमा सन्तुलित रहनुहोस्।"
		case "love":
			return "Stay measured around romance and partnerships.", "प्रेम र साझेदारीमा सन्तुलित रहनुहोस्।"
		case "career":
			return "Stay measured around career and long-term plans.", "करियर र दीर्घकालीन योजनामा सन्तुलित रहनुहोस्।"
		}
	default:
		switch id {
		case "health":
			return "No strong recurring signals for health in this window.", "यस अवधिमा स्वास्थ्यतर्फ बलियो संकेत छैन।"
		case "finance":
			return "No strong recurring signals for finances in this window.", "यस अवधिमा वित्ततर्फ बलियो संकेत छैन।"
		case "family":
			return "No strong recurring signals for family in this window.", "यस अवधिमा परिवारतर्फ बलियो संकेत छैन।"
		case "love":
			return "No strong recurring signals for love in this window.", "यस अवधिमा प्रेमतर्फ बलियो संकेत छैन।"
		case "career":
			return "No strong recurring signals for career in this window.", "यस अवधिमा करियरतर्फ बलियो संकेत छैन।"
		}
	}
	return "No strong signal.", "बलियो संकेत छैन।"
}
