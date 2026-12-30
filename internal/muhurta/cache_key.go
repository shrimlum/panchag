package muhurta

import (
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const dailyCachePrefix = "muhurta:daily:v2"

// DailyCacheKey builds a stable Redis key for Daily.
func DailyCacheKey(req DailyRequest) string {
	y, m, d := req.Date.Date()
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	return fmt.Sprintf("%s:%04d-%02d-%02d:%s:%s:%s:%s:%s:%d:%d",
		dailyCachePrefix, y, m, d, tz,
		domain.FormatCoord6(req.Location.Latitude), domain.FormatCoord6(req.Location.Longitude),
		domain.FormatAlt(req.Location.Altitude),
		req.Ayanamsa.String(), req.BirthNakshatra, req.BirthRashi,
	)
}

// DailyMeta carries request fields not stored in the muhurta blob.
type DailyMeta struct {
	Date     time.Time
	Location domain.Location
	Ayanamsa ephemeris.Ayanamsa
}
