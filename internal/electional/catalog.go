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
	PreferChoghadiya   []string // Amrit, Shubh, Labh
	ForbidCore         []string // Rahu Kalam, …
	ForbidVela         bool
	ForbidGandaMool    bool
	ForbidVinchudo     bool
	RequirePanchakaRah bool // when panchak active, only rahita slots
	BoostWindows       []string
	PreferHoraLords    []string
	PreferLagnaSigns   []string
	RequireAuspTara    bool
	Description        string
	Tags               []string
	RequiredAnchor     string // e.g. birth_date
	AllowedLifeDays    []int
	ForbidLunarMonths  []int
	ForbidTithis       []int
	ForbidAdhika       bool
	ForbidPanchak      bool
}

// PurposeSummary is API metadata for one catalog entry.
type PurposeSummary struct {
	ID             string   `json:"id"`
	NameEN         string   `json:"name_en"`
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
			ID: r.ID, NameEN: r.NameEN, Tags: r.Tags, Description: r.Description,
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
