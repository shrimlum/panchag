package muhurta

import "time"

type interval struct {
	start, end time.Time
}

func overlaps(a, b interval) bool {
	return a.start.Before(b.end) && b.start.Before(a.end)
}

func subtractIntervals(base interval, cuts []interval) []interval {
	cur := []interval{base}
	for _, cut := range cuts {
		var next []interval
		for _, seg := range cur {
			next = append(next, subtractOne(seg, cut)...)
		}
		cur = next
	}
	return cur
}

func subtractOne(seg, cut interval) []interval {
	if !overlaps(seg, cut) {
		return []interval{seg}
	}
	var out []interval
	if cut.start.After(seg.start) {
		out = append(out, interval{seg.start, cut.start})
	}
	if cut.end.Before(seg.end) {
		out = append(out, interval{cut.end, seg.end})
	}
	return out
}

func intersectWithRahita(segs []interval, rahita []PanchakaRahitaWindow) []interval {
	if len(rahita) == 0 {
		return nil
	}
	var out []interval
	for _, seg := range segs {
		for _, r := range rahita {
			iv := intersect(seg, interval{r.Start, r.End})
			if iv.end.After(iv.start) {
				out = append(out, iv)
			}
		}
	}
	return out
}

func intersect(a, b interval) interval {
	start := a.start
	if b.start.After(start) {
		start = b.start
	}
	end := a.end
	if b.end.Before(end) {
		end = b.end
	}
	return interval{start, end}
}
