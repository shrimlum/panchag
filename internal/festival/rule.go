// Package festival loads adyatithi-compatible festival rules and matches them to daily angas.
package festival

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// Timing mirrors adyatithi HinduCalendarEventTiming.
type Timing struct {
	MonthType           string `toml:"month_type" json:"month_type"`
	MonthNumber         int    `toml:"month_number" json:"month_number"` // 0 = any
	AngaType            string `toml:"anga_type" json:"anga_type"`       // tithi | nakshatra | yoga | day
	AngaNumber          int    `toml:"anga_number" json:"anga_number"`
	Kaala               string `toml:"kaala" json:"kaala,omitempty"`
	Priority            string `toml:"priority" json:"priority,omitempty"`
	AdhikaMaasaHandling string `toml:"adhika_maasa_handling" json:"adhika_maasa_handling,omitempty"`
	AnchorFestivalID    string `toml:"anchor_festival_id" json:"anchor_festival_id,omitempty"`
	Offset              int    `toml:"offset" json:"offset,omitempty"`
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

// LoadDir recursively loads *.toml festival rules from root.
func LoadDir(root string) (*Collection, error) {
	c := newCollection()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".toml") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var r Rule
		if err := toml.Unmarshal(b, &r); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		r.SourcePath = path
		if err := c.add(r); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Get returns a rule by id.
func (c *Collection) Get(id string) (Rule, bool) {
	r, ok := c.byID[id]
	return r, ok
}
