package festival

import (
	"strings"

	"github.com/shrimlum/panchang/internal/domain"
)

// TagNepalOnly marks catalog rows shown only when the observer is in Nepal
// (e.g. hills Holi on Purnima alongside Terai Holi the next day).
const TagNepalOnly = "nepal_only"

// Rough Nepal bounds (includes Terai + hills; excludes Delhi/Kolkata cores).
const (
	nepalLatMin = 26.3
	nepalLatMax = 30.5
	nepalLonMin = 80.0
	nepalLonMax = 88.3
)

// InNepal reports whether the observer location is in Nepal.
// Asia/Kathmandu is sufficient; lat/lon bbox covers Nepal places using other TZs.
func InNepal(loc domain.Location) bool {
	if loc.Timezone == "Asia/Kathmandu" {
		return true
	}
	return loc.Latitude >= nepalLatMin && loc.Latitude <= nepalLatMax &&
		loc.Longitude >= nepalLonMin && loc.Longitude <= nepalLonMax
}

// FilterByLocation drops nepal_only matches unless the observer is in Nepal.
func FilterByLocation(ms []Match, loc domain.Location) []Match {
	if InNepal(loc) || len(ms) == 0 {
		return ms
	}
	out := make([]Match, 0, len(ms))
	for _, m := range ms {
		if hasTagFold(m.Tags, TagNepalOnly) {
			continue
		}
		out = append(out, m)
	}
	return out
}

func hasTagFold(tags []string, want string) bool {
	for _, t := range tags {
		if strings.EqualFold(strings.TrimSpace(t), want) {
			return true
		}
	}
	return false
}
