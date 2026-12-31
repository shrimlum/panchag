package places

import (
	"fmt"

	"github.com/ringsaturn/tzf"
)

// TZF wraps ringsaturn/tzf for offline lat/lon → IANA timezone.
type TZF struct {
	finder tzf.F
}

// NewTZF creates a default timezone finder (embeds boundary data).
func NewTZF() (*TZF, error) {
	f, err := tzf.NewDefaultFinder()
	if err != nil {
		return nil, fmt.Errorf("tzf: %w", err)
	}
	return &TZF{finder: f}, nil
}

// Lookup implements TimezoneLookup. Argument order for tzf is longitude, latitude.
func (t *TZF) Lookup(lat, lon float64) (string, error) {
	name := t.finder.GetTimezoneName(lon, lat)
	if name == "" {
		return "", fmt.Errorf("tzf: no timezone for lat=%v lon=%v", lat, lon)
	}
	return name, nil
}
