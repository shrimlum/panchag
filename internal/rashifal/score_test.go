package rashifal

import (
	"strings"
	"testing"
	"time"
)

func TestScoreSignChandraAndJupiter(t *testing.T) {
	// Janma=1 (Mesha). Moon in 1 → chandra balam. Jupiter in 5 → +1.
	// Saturn in 3 (not 1/8/12), Rahu in 4 → no penalty.
	p := PlanetRashis{
		Sun: 2, Moon: 1, Mercury: 2, Venus: 3, Mars: 4,
		Jupiter: 5, Saturn: 3, Rahu: 4, Ketu: 10,
	}
	e, err := ScoreSign(1, p)
	if err != nil {
		t.Fatal(err)
	}
	if !e.ChandraBalam {
		t.Fatal("expected chandra balam")
	}
	if e.Houses["jupiter"] != 5 {
		t.Fatalf("jupiter house=%d", e.Houses["jupiter"])
	}
	if e.Score != 2 {
		t.Fatalf("score=%v want 2", e.Score)
	}
	if e.Tier != TierFavorable {
		t.Fatalf("tier=%s", e.Tier)
	}
	if len(e.Sectors.Positive) < 2 {
		t.Fatalf("positive sectors=%+v", e.Sectors.Positive)
	}
	if e.SummaryEN == "" || e.ScoreExplainEN == "" {
		t.Fatalf("summary=%q explain=%q", e.SummaryEN, e.ScoreExplainEN)
	}
	if !strings.Contains(e.ScoreExplainEN, "Score 2") || !strings.Contains(e.ScoreExplainEN, "favorable") {
		t.Fatalf("explain=%q", e.ScoreExplainEN)
	}
}

func TestScoreSignChallenging(t *testing.T) {
	// Janma=1. Moon in 2 (weak). Jupiter in 1 (not beneficial set). Saturn+Rahu in 1.
	p := PlanetRashis{
		Sun: 1, Moon: 2, Mercury: 1, Venus: 1, Mars: 1,
		Jupiter: 1, Saturn: 1, Rahu: 1, Ketu: 7,
	}
	e, err := ScoreSign(1, p)
	if err != nil {
		t.Fatal(err)
	}
	if e.ChandraBalam {
		t.Fatal("unexpected chandra balam")
	}
	if e.Score != -2 {
		t.Fatalf("score=%v want -2", e.Score)
	}
	if e.Tier != TierChallenging {
		t.Fatalf("tier=%s", e.Tier)
	}
}

func TestScoreAllSignsFilter(t *testing.T) {
	p := PlanetRashis{
		Sun: 1, Moon: 1, Mercury: 1, Venus: 1, Mars: 1,
		Jupiter: 5, Saturn: 3, Rahu: 4, Ketu: 10,
	}
	all, err := ScoreAllSigns(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 12 {
		t.Fatalf("len=%d", len(all))
	}
	one, err := ScoreAllSigns(p, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0].Rashi != 5 {
		t.Fatalf("%+v", one)
	}
}

func TestWeekBoundsMonSun(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-09-09 is Wednesday → week Mon 7 … Sun 13
	date := time.Date(2026, 9, 9, 0, 0, 0, 0, time.UTC)
	from, to := weekBoundsMonSun(date, loc)
	if from.String() != "2026-09-07" || to.String() != "2026-09-13" {
		t.Fatalf("from=%s to=%s", from, to)
	}
}

func TestSampleDaysMonthAndYear(t *testing.T) {
	from, to := monthBounds(2026, time.September)
	days := sampleDays(PeriodMonth, from, to)
	if len(days) < 10 || len(days) > 11 {
		t.Fatalf("month samples=%d", len(days))
	}
	if days[0].Day != 1 {
		t.Fatalf("first=%v", days[0])
	}
	yFrom, yTo := yearBounds(2026)
	ydays := sampleDays(PeriodYear, yFrom, yTo)
	if len(ydays) != 12 {
		t.Fatalf("year samples=%d", len(ydays))
	}
	if ydays[0].String() != "2026-01-01" || ydays[11].String() != "2026-12-01" {
		t.Fatalf("%v … %v", ydays[0], ydays[11])
	}
}

func TestAggregateSigns(t *testing.T) {
	p := PlanetRashis{
		Sun: 1, Moon: 1, Mercury: 1, Venus: 1, Mars: 1,
		Jupiter: 5, Saturn: 3, Rahu: 4, Ketu: 10,
	}
	d1, _ := ScoreAllSigns(p, 1)
	d2, _ := ScoreAllSigns(p, 1)
	// Flip moon weak on day 3 for average.
	p2 := p
	p2.Moon = 2
	d3, _ := ScoreAllSigns(p2, 1)
	out := aggregateSigns([][]SignEntry{d1, d2, d3}, 2)
	if len(out) != 1 {
		t.Fatalf("%+v", out)
	}
	// scores: 2, 2, 1 → mean 1.666… → 1.7
	if out[0].Score != 1.7 {
		t.Fatalf("score=%v", out[0].Score)
	}
	if out[0].Tier != TierFavorable {
		t.Fatalf("tier=%s", out[0].Tier)
	}
	// jupiter_5 on all 3 days; chandra_balam on 2/3 → both sectors kept at minDays=2
	if len(out[0].Sectors.Positive) < 1 {
		t.Fatalf("sectors=%+v", out[0].Sectors)
	}
	if out[0].ScoreExplainEN == "" {
		t.Fatal("missing score explain after aggregate")
	}
}
