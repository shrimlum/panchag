package electional

import "time"

type interval struct {
	start, end time.Time
}

func overlaps(a, b interval) bool {
	return a.start.Before(b.end) && b.start.Before(a.end)
}
