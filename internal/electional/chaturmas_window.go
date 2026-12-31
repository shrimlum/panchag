package electional

import "time"

const electionalCacheCap = 256

func chaturmasScanNeeded(start, end time.Time) bool {
	if start.IsZero() {
		return true
	}
	if end.IsZero() {
		end = start
	}
	windowStart := time.Date(start.Year(), time.May, 1, 0, 0, 0, 0, time.UTC)
	windowEnd := time.Date(start.Year(), time.December, 15, 0, 0, 0, 0, time.UTC)
	if start.Year() != end.Year() {
		return true
	}
	return !end.Before(windowStart) && !start.After(windowEnd)
}

func capCache[K comparable, V any](m map[K]V) {
	if len(m) < electionalCacheCap {
		return
	}
	n := 0
	for k := range m {
		delete(m, k)
		n++
		if n >= electionalCacheCap/4 {
			return
		}
	}
}
