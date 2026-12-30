package domain

import (
	"fmt"
	"math"
)

// FormatCoord6 rounds a latitude/longitude to 6 decimal places for stable cache keys.
func FormatCoord6(v float64) string {
	return fmt.Sprintf("%.6f", math.Round(v*1e6)/1e6)
}

// FormatCoord3 rounds a latitude/longitude to 3 decimal places (~100 m) for scan caches.
func FormatCoord3(v float64) string {
	return fmt.Sprintf("%.3f", math.Round(v*1e3)/1e3)
}

// FormatAlt rounds altitude in meters for cache keys.
func FormatAlt(v float64) string {
	return fmt.Sprintf("%.0f", math.Round(v))
}
