package rashifal

import (
	"strings"
	"testing"
)

func TestExplainScoreFavorable(t *testing.T) {
	en, ne := ExplainScore(2, TierFavorable, []string{"chandra_balam", "jupiter_5"})
	if !strings.Contains(en, "Score 2") || !strings.Contains(en, "favorable") {
		t.Fatalf("en=%q", en)
	}
	if !strings.Contains(en, "+1 Chandra balam") || !strings.Contains(en, "+1 Jupiter in 5th") {
		t.Fatalf("en=%q", en)
	}
	if ne == "" {
		t.Fatal("ne empty")
	}
}

func TestExplainScoreChallenging(t *testing.T) {
	en, _ := ExplainScore(-2, TierChallenging, []string{"saturn_1", "rahu_1"})
	if !strings.Contains(en, "challenging") || !strings.Contains(en, "−1 Saturn") {
		t.Fatalf("en=%q", en)
	}
}

func TestExplainScoreMixedEmpty(t *testing.T) {
	en, ne := ExplainScore(0, TierMixed, nil)
	if !strings.Contains(en, "mixed") || !strings.Contains(en, "no scored contributions") {
		t.Fatalf("en=%q", en)
	}
	if ne == "" {
		t.Fatal("ne empty")
	}
}

func TestScoreGuideV2(t *testing.T) {
	g := ScoreGuideV2()
	if g.Scheme != SchemeMoonSignGocharaV2 {
		t.Fatalf("scheme=%s", g.Scheme)
	}
	if len(g.RulesEN) < 4 || len(g.RulesNE) < 4 {
		t.Fatalf("%+v", g)
	}
	if g.TiersEN["favorable"] == "" || g.TiersNE["favorable"] == "" {
		t.Fatalf("tiers=%+v", g)
	}
}
