package festival

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Timing mirrors adyatithi HinduCalendarEventTiming.
type Timing struct {
	MonthType           string   `toml:"month_type" json:"month_type"`
	MonthNumber         int      `toml:"month_number" json:"month_number"` // 0 = any
	AngaType            string   `toml:"anga_type" json:"anga_type"`       // tithi | nakshatra | yoga | day
	AngaNumber          int      `toml:"anga_number" json:"anga_number"`
	Kaala               string   `toml:"kaala" json:"kaala,omitempty"`
	KaalaFallbacks      []string `toml:"kaala_fallbacks" json:"kaala_fallbacks,omitempty"` // ordered after Kaala
	Priority            string   `toml:"priority" json:"priority,omitempty"`
	AdhikaMaasaHandling string   `toml:"adhika_maasa_handling" json:"adhika_maasa_handling,omitempty"`
	AnchorFestivalID    string   `toml:"anchor_festival_id" json:"anchor_festival_id,omitempty"`
	Offset              int      `toml:"offset" json:"offset,omitempty"`
}

// KaalaChain returns primary kaala then fallbacks (empty primary → sunrise).
func (t Timing) KaalaChain() []string {
	primary := strings.TrimSpace(t.Kaala)
	out := make([]string, 0, 1+len(t.KaalaFallbacks))
	if primary != "" {
		out = append(out, primary)
	} else {
		out = append(out, "सूर्योदयः")
	}
	for _, fb := range t.KaalaFallbacks {
		fb = strings.TrimSpace(fb)
		if fb == "" {
			continue
		}
		dup := false
		for _, e := range out {
			if e == fb {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, fb)
		}
	}
	return out
}

// Rule is one festival definition (adyatithi TOML shape).
type Rule struct {
	ID          string              `toml:"id" json:"id"`
	Tags        []string            `toml:"tags" json:"tags,omitempty"`
	Timing      Timing              `toml:"timing" json:"timing"`
	Names       map[string][]string `toml:"names" json:"names,omitempty"`
	Description map[string]string   `toml:"description" json:"description,omitempty"`
	SourcePath  string              `toml:"-" json:"source_path,omitempty"`
}

// DisplayName prefers English, then Sanskrit, then id.
func (r Rule) DisplayName() string {
	if r.Names != nil {
		if en := r.Names["en"]; len(en) > 0 {
			return en[0]
		}
		if sa := r.Names["sa"]; len(sa) > 0 {
			return sa[0]
		}
	}
	return r.ID
}

// Collection is an in-memory rule set.
type Collection struct {
	Rules []Rule
	byID  map[string]Rule
}

// Get returns a rule by id.
func (c *Collection) Get(id string) (Rule, bool) {
	r, ok := c.byID[id]
	return r, ok
}

// Load opens festival rules from path:
//   - directory → festivals.tsv inside the directory
//   - *.tsv / *.csv → flat catalog
func Load(path string) (*Collection, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		tsv := filepath.Join(path, "festivals.tsv")
		if _, err := os.Stat(tsv); err != nil {
			return nil, fmt.Errorf("festival: no festivals.tsv under %s (TOML trees: use festivals-import-adyatithi)", path)
		}
		return LoadTSV(tsv)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".tsv", ".csv":
		return LoadTSV(path)
	default:
		return nil, fmt.Errorf("festival: unsupported rules path %q (use .tsv)", path)
	}
}

// DefaultRulesPath picks festivals.tsv under root.
func DefaultRulesPath(root string) string {
	return filepath.Join(root, "festivals.tsv")
}

func newCollection() *Collection {
	return &Collection{byID: map[string]Rule{}}
}

// NewCollection returns an empty rule set.
func NewCollection() *Collection {
	return newCollection()
}

func (c *Collection) add(r Rule) error {
	if r.ID == "" {
		return fmt.Errorf("festival rule missing id")
	}
	if r.Timing.Priority == "" {
		r.Timing.Priority = "puurvaviddha"
	}
	if r.Timing.Kaala == "" {
		r.Timing.Kaala = "सूर्योदयः"
	}
	if _, exists := c.byID[r.ID]; exists {
		return fmt.Errorf("duplicate festival id %q", r.ID)
	}
	c.Rules = append(c.Rules, r)
	c.byID[r.ID] = r
	return nil
}

// Add appends a rule (public for importers).
func (c *Collection) Add(r Rule) error {
	return c.add(r)
}

// SupportedForImport reports whether an adyatithi-style rule can be matched
// by the current engine (lunar tithi/nakshatra/yoga; sunrise, nishita, or
// arunodaya+vaishnava kaala).
func SupportedForImport(r Rule) bool {
	if r.Timing.AnchorFestivalID != "" {
		return false
	}
	if r.Timing.MonthType == "" && r.Timing.AngaType == "" {
		return false
	}
	mt := strings.ToLower(r.Timing.MonthType)
	if mt != "" && mt != "lunar_month" {
		return false
	}
	switch strings.ToLower(r.Timing.AngaType) {
	case "tithi", "nakshatra", "yoga":
	default:
		return false
	}
	k := strings.TrimSpace(r.Timing.Kaala)
	switch k {
	case "", "सूर्योदयः", "निशीथः", "निशीथ":
		return true
	case "अरुणोदयः", "अरुणोदय":
		p := strings.ToLower(strings.TrimSpace(r.Timing.Priority))
		return p == "vaishnava" || p == "vaisnava"
	default:
		lk := strings.ToLower(k)
		if lk == "nishita" || lk == "nishithah" {
			return true
		}
		if lk == "arunodaya" {
			p := strings.ToLower(strings.TrimSpace(r.Timing.Priority))
			return p == "vaishnava" || p == "vaisnava"
		}
		return false
	}
}
