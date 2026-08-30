package electional

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// PurposeRule is one row from purposes.tsv.
type PurposeRule struct {
	ID                 string
	NameEN             string
	PreferChoghadiya   []string
	ForbidCore         []string
	ForbidVela         bool
	ForbidGandaMool    bool
	ForbidVinchudo     bool
	RequirePanchakaRah bool
	BoostWindows       []string
	PreferHoraLords    []string
	PreferLagnaSigns   []string
	RequireAuspTara    bool
	Description        string
	Tags               []string
	RequiredAnchor     string
	AllowedLifeDays    []int
	ForbidLunarMonths  []int
	ForbidTithis       []int
	ForbidAdhika       bool
	ForbidPanchak      bool
	Category           string
	UIMode             string
	DrikRef            string
	ForbidChaturmas    bool
	ForbidShukraCombust bool
	ForbidGuruCombust  bool
	MinWindowMinutes   int
	MaxStartHour       int
	AllowWeekdays      []int // 0=Sunday … 6=Saturday
	AllowTithis        []int
	AllowNakshatras    []int
	ForbidLagnaSigns   []string
	ForbidPitruPaksha  bool
	ForbidEclipseSutak bool
	ForbidWeekdays     []int
	ForbidNakshatras   []int
	ForbidWindowNakshatras []int
	ForbidYogaQuality  string
	ForbidKaranas      []string
	ForbidCombustAtWindow []string
	BoostWeekdays         []int
	BoostTithis           []int
	BoostNakshatras       []int
}

// PurposeSummary is API metadata for one catalog entry.
type PurposeSummary struct {
	ID             string   `json:"id"`
	NameEN         string   `json:"name_en"`
	Category       string   `json:"category,omitempty"`
	UIMode         string   `json:"ui_mode,omitempty"`
	DrikRef        string   `json:"drik_ref,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	RequiredParams []string `json:"required_params,omitempty"`
	Description    string   `json:"description,omitempty"`
}

// Catalog holds purpose rules.
type Catalog struct {
	Rules []PurposeRule
	byID  map[string]PurposeRule
}

// LoadTSV loads data/electional/purposes.tsv.
func LoadTSV(path string) (*Catalog, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(b), "\n")
	c := &Catalog{byID: map[string]PurposeRule{}}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if i == 0 && cols[0] == "id" {
			continue
		}
		if len(cols) < 12 {
			return nil, fmt.Errorf("electional tsv line %d: want >=12 cols", i+1)
		}
		r := PurposeRule{
			ID:                 cols[0],
			NameEN:             cols[1],
			PreferChoghadiya:   splitPipe(cols[2]),
			ForbidCore:         splitPipe(cols[3]),
			ForbidVela:         parseBool(cols[4]),
			ForbidGandaMool:    parseBool(cols[5]),
			ForbidVinchudo:     parseBool(cols[6]),
			RequirePanchakaRah: parseBool(cols[7]),
			BoostWindows:       splitPipe(cols[8]),
			PreferHoraLords:    splitPipe(cols[9]),
			PreferLagnaSigns:   splitPipe(cols[10]),
			RequireAuspTara:    parseBool(cols[11]),
		}
		if len(cols) > 12 {
			r.Description = cols[12]
		}
		if len(cols) > 13 {
			r.Tags = splitPipe(cols[13])
		}
		if len(cols) > 14 {
			r.RequiredAnchor = strings.TrimSpace(cols[14])
		}
		if len(cols) > 15 {
			r.AllowedLifeDays = splitPipeInts(cols[15])
		}
		if len(cols) > 16 {
			r.ForbidLunarMonths = splitPipeInts(cols[16])
		}
		if len(cols) > 17 {
			r.ForbidTithis = splitPipeInts(cols[17])
		}
		if len(cols) > 18 {
			r.ForbidAdhika = parseBool(cols[18])
		}
		if len(cols) > 19 {
			r.ForbidPanchak = parseBool(cols[19])
		}
		if len(cols) > 20 {
			r.Category = strings.TrimSpace(cols[20])
		}
		if len(cols) > 21 {
			r.UIMode = strings.TrimSpace(cols[21])
		}
		if len(cols) > 22 {
			r.DrikRef = strings.TrimSpace(cols[22])
		}
		if len(cols) > 23 {
			r.ForbidChaturmas = parseBool(cols[23])
		}
		if len(cols) > 24 {
			r.ForbidShukraCombust = parseBool(cols[24])
		}
		if len(cols) > 25 {
			r.ForbidGuruCombust = parseBool(cols[25])
		}
		if len(cols) > 26 {
			r.MinWindowMinutes, _ = strconv.Atoi(strings.TrimSpace(cols[26]))
		}
		if len(cols) > 27 {
			r.MaxStartHour, _ = strconv.Atoi(strings.TrimSpace(cols[27]))
		}
		if len(cols) > 28 {
			r.AllowWeekdays = splitPipeInts(cols[28])
		}
		if len(cols) > 29 {
			r.AllowTithis = splitPipeInts(cols[29])
		}
		if len(cols) > 30 {
			r.AllowNakshatras = splitPipeInts(cols[30])
		}
		if len(cols) > 31 {
			r.ForbidLagnaSigns = splitPipe(cols[31])
		}
		if len(cols) > 32 {
			r.ForbidPitruPaksha = parseBool(cols[32])
		}
		if len(cols) > 33 {
			r.ForbidEclipseSutak = parseBool(cols[33])
		}
		if len(cols) > 34 {
			r.ForbidWeekdays = splitPipeInts(cols[34])
		}
		if len(cols) > 35 {
			r.ForbidNakshatras = splitPipeInts(cols[35])
		}
		if len(cols) > 36 {
			r.ForbidWindowNakshatras = splitPipeInts(cols[36])
		}
		if len(cols) > 37 {
			r.ForbidYogaQuality = strings.TrimSpace(cols[37])
		}
		if len(cols) > 38 {
			r.ForbidKaranas = splitPipe(cols[38])
		}
		if len(cols) > 39 {
			r.ForbidCombustAtWindow = splitPipe(cols[39])
		}
		if len(cols) > 40 {
			r.BoostWeekdays = splitPipeInts(cols[40])
		}
		if len(cols) > 41 {
			r.BoostTithis = splitPipeInts(cols[41])
		}
		if len(cols) > 42 {
			r.BoostNakshatras = splitPipeInts(cols[42])
		}
		applyPurposeDefaults(&r)
		if r.ID == "" {
			return nil, fmt.Errorf("electional tsv line %d: empty id", i+1)
		}
		if _, ok := c.byID[r.ID]; ok {
			return nil, fmt.Errorf("duplicate purpose %s", r.ID)
		}
		c.Rules = append(c.Rules, r)
		c.byID[r.ID] = r
	}
	return c, nil
}

func applyPurposeDefaults(r *PurposeRule) {
	if r.Category == "" {
		r.Category = "other"
	}
	if r.UIMode == "" {
		r.UIMode = "daily"
	}
}

func (c *Catalog) Get(id string) (PurposeRule, bool) {
	if c == nil {
		return PurposeRule{}, false
	}
	r, ok := c.byID[id]
	return r, ok
}

// List returns catalog entries for API discovery.
func (c *Catalog) List() []PurposeSummary {
	if c == nil {
		return nil
	}
	out := make([]PurposeSummary, 0, len(c.Rules))
	for _, r := range c.Rules {
		ps := PurposeSummary{
			ID: r.ID, NameEN: r.NameEN, Category: r.Category, UIMode: r.UIMode,
			DrikRef: r.DrikRef, Tags: r.Tags, Description: r.Description,
		}
		if r.RequiredAnchor != "" {
			ps.RequiredParams = []string{r.RequiredAnchor}
		}
		if r.RequireAuspTara {
			ps.RequiredParams = append(ps.RequiredParams, "birth_nakshatra (recommended)")
		}
		out = append(out, ps)
	}
	return out
}

func splitPipe(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseBool(s string) bool {
	b, _ := strconv.ParseBool(strings.TrimSpace(s))
	return b
}

func splitPipeInts(s string) []int {
	parts := splitPipe(s)
	if len(parts) == 0 {
		return nil
	}
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		out = append(out, n)
	}
	return out
}
