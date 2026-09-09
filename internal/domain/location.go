package domain

import (
	"fmt"
	"math"
)

// FormatCoord6 rounds a latitude/longitude to 6 decimal places for stable cache keys.
func FormatCoord6(v float64) string {
	return fmt.Sprintf("%.6f", math.Round(v*1e6)/1e6)
}
