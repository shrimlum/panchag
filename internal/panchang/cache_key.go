package panchang

import (
	"fmt"
	"math"
)

const dailyCachePrefix = "panchang:daily:v2"

// DailyCacheKey builds a stable Redis key for Daily.
func DailyCacheKey(req DailyRequest) string {
	y, m, d := req.Date.Date()
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	return fmt.Sprintf("%s:%04d-%02d-%02d:%s:%s:%s:%s",
		dailyCachePrefix, y, m, d, tz,
		roundCoord(req.Location.Latitude), roundCoord(req.Location.Longitude),
		req.Ayanamsa.String(),
	)
}

func roundCoord(v float64) string {
	return fmt.Sprintf("%.6f", math.Round(v*1e6)/1e6)
}
