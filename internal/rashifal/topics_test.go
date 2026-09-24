package rashifal

import (
	"strings"
	"testing"
)

func TestBuildTopicsAlwaysFive(t *testing.T) {
	topics := BuildTopics(Sectors{})
	if len(topics) != 5 {
		t.Fatalf("len=%d want 5", len(topics))
	}
	want := []string{"health", "finance", "family", "love", "career"}
	for i, id := range want {
		if topics[i].ID != id {
			t.Fatalf("topics[%d]=%q want %q", i, topics[i].ID, id)
		}
		if topics[i].Status != TopicNeutral {
			t.Fatalf("%s status=%q want neutral", id, topics[i].Status)
		}
		if topics[i].LabelEN == "" || topics[i].LabelNE == "" {
			t.Fatalf("%s missing labels", id)
		}
		if topics[i].BlurbEN == "" || topics[i].BlurbNE == "" {
			t.Fatalf("%s missing blurbs", id)
		}
	}
	career := topicByID(topics, "career")
	if career.LabelEN != "Career" || career.LabelNE != "व्यवसाय" {
		t.Fatalf("career labels=%q/%q", career.LabelEN, career.LabelNE)
	}
	if !strings.Contains(career.BlurbEN, "steady") {
		t.Fatalf("neutral career blurb too vague: %q", career.BlurbEN)
	}
}

func TestBuildTopicsCautiousWins(t *testing.T) {
	sec := Sectors{
		Positive: []SectorHit{{House: 1, ID: "self", Reason: "chandra_balam", LabelEN: "Self & health", LabelNE: "आत्म"}},
		Cautious: []SectorHit{{House: 1, ID: "self", Reason: "saturn_1", LabelEN: "Self & health", LabelNE: "आत्म"}},
	}
	topics := BuildTopics(sec)
	h := topicByID(topics, "health")
	if h.Status != TopicCautious {
		t.Fatalf("health=%+v", h)
	}
	if !containsStr(h.Drivers, "saturn_1") {
		t.Fatalf("drivers=%v", h.Drivers)
	}
}

func TestBuildTopicsPositiveLoveAndCareer(t *testing.T) {
	sec := Sectors{
		Positive: []SectorHit{
			{House: 5, ID: "creativity", Reason: "jupiter_5", LabelEN: "Creativity & romance", LabelNE: "सिर्जना"},
			{House: 9, ID: "fortune", Reason: "jupiter_9", LabelEN: "Fortune & travel", LabelNE: "भाग्य"},
		},
	}
	topics := BuildTopics(sec)
	love := topicByID(topics, "love")
	if love.Status != TopicPositive || !containsStr(love.Drivers, "jupiter_5") {
		t.Fatalf("love=%+v", love)
	}
	career := topicByID(topics, "career")
	if career.Status != TopicPositive || !containsStr(career.Drivers, "jupiter_9") {
		t.Fatalf("career=%+v", career)
	}
	if career.LabelEN != "Career" || career.LabelNE != "व्यवसाय" {
		t.Fatalf("career labels=%q/%q", career.LabelEN, career.LabelNE)
	}
	if !strings.Contains(love.BlurbEN, "Jupiter") || !strings.Contains(love.BlurbNE, "गुरु") {
		t.Fatalf("love blurb should name driver: en=%q ne=%q", love.BlurbEN, love.BlurbNE)
	}
	if !strings.Contains(career.BlurbEN, "Career") || !strings.Contains(career.BlurbEN, "Jupiter") {
		t.Fatalf("career blurb=%q", career.BlurbEN)
	}
}

func TestScoreSignIncludesTopics(t *testing.T) {
	p := PlanetRashis{
		Sun: 2, Moon: 1, Mercury: 2, Venus: 3, Mars: 4,
		Jupiter: 5, Saturn: 3, Rahu: 4, Ketu: 10,
	}
	e, err := ScoreSign(1, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Topics) != 5 {
		t.Fatalf("topics=%d", len(e.Topics))
	}
	love := topicByID(e.Topics, "love")
	if love.Status != TopicPositive {
		t.Fatalf("love=%+v sectors=%+v", love, e.Sectors)
	}
}

func topicByID(topics []Topic, id string) Topic {
	for _, t := range topics {
		if t.ID == id {
			return t
		}
	}
	return Topic{}
}

func containsStr(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
