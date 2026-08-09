// Package adyimport loads adyatithi-style TOML festival trees into a Collection.
// Kept separate so the API binary does not link go-toml (runtime uses TSV only).
package adyimport

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"

	"github.com/shrimlum/panchang/internal/festival"
)

// LoadDir recursively loads *.toml festival rules from root.
func LoadDir(root string) (*festival.Collection, error) {
	c := festival.NewCollection()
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
		var r festival.Rule
		if err := toml.Unmarshal(b, &r); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		r.SourcePath = path
		if err := c.Add(r); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}
