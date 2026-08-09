package festival

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Load opens festival rules from path:
//   - directory → recursive *.toml (adyatithi layout)
//   - *.tsv / *.csv → flat catalog
//   - *.db / *.sqlite / *.sqlite3 → SQLite catalog
func Load(path string) (*Collection, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return LoadDir(path)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".tsv", ".csv":
		return LoadTSV(path)
	case ".db", ".sqlite", ".sqlite3":
		return LoadSQLite(path)
	default:
		return nil, fmt.Errorf("festival: unsupported rules path %q (use dir, .tsv, or .sqlite)", path)
	}
}

// DefaultRulesPath picks the best catalog under root (TSV → SQLite → TOML dir).
func DefaultRulesPath(root string) string {
	for _, name := range []string{"festivals.tsv", "festivals.db", "festivals.sqlite"} {
		p := filepath.Join(root, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return root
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
// by the current engine (lunar tithi/nakshatra/yoga; sunrise or nishita kaala).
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
	default:
		lk := strings.ToLower(k)
		return lk == "nishita" || lk == "nishithah"
	}
}
