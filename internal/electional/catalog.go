package electional

// PurposeRule is one row from purposes.tsv.
type PurposeRule struct {
	ID                     string
	NameEN                 string
	PreferChoghadiya       []string
	ForbidCore             []string
	ForbidVela             bool
	ForbidGandaMool        bool
	ForbidVinchudo         bool
	RequirePanchakaRah     bool
	BoostWindows           []string
	PreferHoraLords        []string
	PreferLagnaSigns       []string
	RequireAuspTara        bool
	Description            string
	Tags                   []string
	RequiredAnchor         string
	AllowedLifeDays        []int
	ForbidLunarMonths      []int
	ForbidTithis           []int
	ForbidAdhika           bool
	ForbidPanchak          bool
	Category               string
	UIMode                 string
	DrikRef                string
	ForbidChaturmas        bool
	ForbidShukraCombust    bool
	ForbidGuruCombust      bool
	MinWindowMinutes       int
	MaxStartHour           int
	AllowWeekdays          []int // 0=Sunday … 6=Saturday
	AllowTithis            []int
	AllowNakshatras        []int
	ForbidLagnaSigns       []string
	ForbidPitruPaksha      bool
	ForbidEclipseSutak     bool
	ForbidWeekdays         []int
	ForbidNakshatras       []int
	ForbidWindowNakshatras []int
	ForbidYogaQuality      string
	ForbidKaranas          []string
	ForbidCombustAtWindow  []string
	BoostWeekdays          []int
	BoostTithis            []int
	BoostNakshatras        []int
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
