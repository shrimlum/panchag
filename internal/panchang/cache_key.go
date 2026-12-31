package panchang

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
)

const dailyCachePrefix = "panchang:daily:v3"

// DailyCacheKey builds a stable Redis key for Daily.
func DailyCacheKey(req DailyRequest) string {
	y, m, d := req.Date.Date()
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	return fmt.Sprintf("%s:%04d-%02d-%02d:%s:%s:%s:%s:%s",
		dailyCachePrefix, y, m, d, tz,
		domain.FormatCoord6(req.Location.Latitude), domain.FormatCoord6(req.Location.Longitude),
		domain.FormatAlt(req.Location.Altitude),
		req.Ayanamsa.String(),
	)
}
