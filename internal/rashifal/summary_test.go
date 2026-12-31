package rashifal

import (
	"strings"
	"testing"
)

func TestBuildSummaryBoth(t *testing.T) {
	sec := Sectors{
		Positive: []SectorHit{{LabelEN: "Creativity & romance", LabelNE: "सिर्जना र प्रेम"}},
		Cautious: []SectorHit{{LabelEN: "Obstacles & sudden change", LabelNE: "बाधा र अचानक परिवर्तन"}},
	}
	en, ne := BuildSummary(sec)
	if !strings.Contains(en, "Creativity & romance") || !strings.Contains(en, "Obstacles & sudden change") {
		t.Fatalf("en=%q", en)
	}
	if !strings.Contains(ne, "सिर्जना र प्रेम") || !strings.Contains(ne, "बाधा र अचानक परिवर्तन") {
		t.Fatalf("ne=%q", ne)
	}
}

func TestBuildSummaryEmpty(t *testing.T) {
	en, ne := BuildSummary(Sectors{})
	if en != "" || ne != "" {
		t.Fatalf("en=%q ne=%q", en, ne)
	}
}

func TestBuildSummaryOnlyPositive(t *testing.T) {
	en, ne := BuildSummary(Sectors{
		Positive: []SectorHit{{LabelEN: "Career & status", LabelNE: "व्यवसाय र प्रतिष्ठा"}},
	})
	if !strings.Contains(en, "Favorable for") || strings.Contains(en, "cautious") {
		t.Fatalf("en=%q", en)
	}
	if ne == "" {
		t.Fatal("ne empty")
	}
}
