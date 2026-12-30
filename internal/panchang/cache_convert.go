package panchang

import "time"

func bodyID(name string) uint8 {
	switch name {
	case "Sun":
		return 1
	case "Moon":
		return 2
	case "Mars":
		return 3
	case "Mercury":
		return 4
	case "Jupiter":
		return 5
	case "Venus":
		return 6
	case "Saturn":
		return 7
	case "Rahu":
		return 8
	case "Ketu":
		return 9
	default:
		return 0
	}
}

func bodyFromID(id uint8) string {
	switch id {
	case 1:
		return "Sun"
	case 2:
		return "Moon"
	case 3:
		return "Mars"
	case 4:
		return "Mercury"
	case 5:
		return "Jupiter"
	case 6:
		return "Venus"
	case 7:
		return "Saturn"
	case 8:
		return "Rahu"
	case 9:
		return "Ketu"
	default:
		return "Unknown"
	}
}

func timePtrMillis(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.UnixMilli()
}

func millisPtr(ms int64) *time.Time {
	if ms == 0 {
		return nil
	}
	t := time.UnixMilli(ms).UTC()
	return &t
}

func millisTime(ms int64) time.Time {
	return time.UnixMilli(ms).UTC()
}

func formatDate(y int, m time.Month, d int) string {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}
