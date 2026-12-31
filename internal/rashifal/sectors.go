package rashifal

import (
	"fmt"
	"sort"
)

// SectorHit is one life-area flagged as positive or cautious.
type SectorHit struct {
	House   int    `json:"house"`
	ID      string `json:"id"`
	LabelEN string `json:"label_en"`
	LabelNE string `json:"label_ne"`
	Reason  string `json:"reason"`
}

// Sectors groups supportive vs caution life areas.
type Sectors struct {
	Positive []SectorHit `json:"positive"`
	Cautious []SectorHit `json:"cautious"`
}

type sectorDef struct {
	ID      string
	LabelEN string
	LabelNE string
}

var sectorCatalog = [13]sectorDef{
	{},
	{ID: "self", LabelEN: "Self & health", LabelNE: "आत्म र स्वास्थ्य"},
	{ID: "wealth", LabelEN: "Wealth & family", LabelNE: "धन र परिवार"},
	{ID: "effort", LabelEN: "Effort & short travel", LabelNE: "प्रयास र छोटो यात्रा"},
	{ID: "home", LabelEN: "Home & peace", LabelNE: "घर र मनको शान्ति"},
	{ID: "creativity", LabelEN: "Creativity & romance", LabelNE: "सिर्जना र प्रेम"},
	{ID: "stress", LabelEN: "Stress & rivals", LabelNE: "तनाव र विरोधी"},
	{ID: "partnerships", LabelEN: "Partnerships", LabelNE: "साझेदारी"},
	{ID: "obstacles", LabelEN: "Obstacles & sudden change", LabelNE: "बाधा र अचानक परिवर्तन"},
	{ID: "fortune", LabelEN: "Fortune & travel", LabelNE: "भाग्य र यात्रा"},
	{ID: "career", LabelEN: "Career & status", LabelNE: "व्यवसाय र प्रतिष्ठा"},
	{ID: "gains", LabelEN: "Gains & network", LabelNE: "लाभ र सञ्जाल"},
	{ID: "expenses", LabelEN: "Expenses & isolation", LabelNE: "खर्च र एकान्त"},
}

func sectorByHouse(house int) sectorDef {
	if house < 1 || house > 12 {
		return sectorDef{}
	}
	return sectorCatalog[house]
}

func hitFromHouse(house int, reason string) SectorHit {
	d := sectorByHouse(house)
	return SectorHit{
		House: house, ID: d.ID, LabelEN: d.LabelEN, LabelNE: d.LabelNE, Reason: reason,
	}
}

// ClassifySectors maps gochara houses + chandra balam into positive/cautious sectors.
func ClassifySectors(houses map[string]int, chandraBalam bool) Sectors {
	posByHouse := map[int]SectorHit{}
	cautByHouse := map[int]SectorHit{}

	if chandraBalam {
		posByHouse[1] = hitFromHouse(1, "chandra_balam")
	}
	if jh, ok := houses["jupiter"]; ok {
		switch jh {
		case 2, 5, 7, 9, 11:
			posByHouse[jh] = hitFromHouse(jh, fmt.Sprintf("jupiter_%d", jh))
		}
	}
	if sh, ok := houses["saturn"]; ok {
		switch sh {
		case 1, 8, 12:
			cautByHouse[sh] = hitFromHouse(sh, fmt.Sprintf("saturn_%d", sh))
		}
	}
	if rh, ok := houses["rahu"]; ok {
		switch rh {
		case 1, 8, 12:
			cautByHouse[rh] = hitFromHouse(rh, fmt.Sprintf("rahu_%d", rh))
		}
	}

	// Cautious wins on conflict.
	for h := range cautByHouse {
		delete(posByHouse, h)
	}

	return Sectors{
		Positive: sortedHits(posByHouse),
		Cautious: sortedHits(cautByHouse),
	}
}

func sortedHits(byHouse map[int]SectorHit) []SectorHit {
	if len(byHouse) == 0 {
		return []SectorHit{}
	}
	keys := make([]int, 0, len(byHouse))
	for h := range byHouse {
		keys = append(keys, h)
	}
	sort.Ints(keys)
	out := make([]SectorHit, 0, len(keys))
	for _, h := range keys {
		out = append(out, byHouse[h])
	}
	return out
}

// AggregateSectors keeps hits whose reason appeared on at least minDays samples.
func AggregateSectors(daily []Sectors, minDays int) Sectors {
	type counted struct {
		hit   SectorHit
		count int
		caut  bool
	}
	byReason := map[string]*counted{}
	for _, day := range daily {
		for _, h := range day.Positive {
			c := byReason[h.Reason]
			if c == nil {
				byReason[h.Reason] = &counted{hit: h, count: 1, caut: false}
			} else {
				c.count++
			}
		}
		for _, h := range day.Cautious {
			c := byReason[h.Reason]
			if c == nil {
				byReason[h.Reason] = &counted{hit: h, count: 1, caut: true}
			} else {
				c.count++
				c.caut = true
			}
		}
	}
	posByHouse := map[int]SectorHit{}
	cautByHouse := map[int]SectorHit{}
	for _, c := range byReason {
		if c.count < minDays {
			continue
		}
		if c.caut {
			cautByHouse[c.hit.House] = c.hit
		} else {
			posByHouse[c.hit.House] = c.hit
		}
	}
	for h := range cautByHouse {
		delete(posByHouse, h)
	}
	return Sectors{
		Positive: sortedHits(posByHouse),
		Cautious: sortedHits(cautByHouse),
	}
}
