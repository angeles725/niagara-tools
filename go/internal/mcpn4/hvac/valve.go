package hvac

import "time"

// Settled finds the periods cmd was at or under closedAtMost, each with its start moved settle later (the
// minutes right after closing are ignored: the coil is still draining); a period that ends before its moved
// start is dropped. A command already closed at its first sample counts from there.
func Settled(cmd Input, end time.Time, closedAtMost float64, settle time.Duration) []Period {
	var out []Period
	for _, p := range Find([]Input{cmd}, nil, Options{End: end}, func(_ time.Time, v []float64) (bool, float64) {
		return v[0] <= closedAtMost, 0
	}) {
		p.Start = p.Start.Add(settle)
		if p.Start.Before(p.End) {
			out = append(out, p)
		}
	}
	return out
}

// Starts are the start times of ps.
func Starts(ps []Period) []time.Time {
	var out []time.Time
	for _, p := range ps {
		out = append(out, p.Start)
	}
	return out
}

// Within reports whether t falls inside one of ps.
func Within(ps []Period, t time.Time) bool {
	for _, p := range ps {
		if !t.Before(p.Start) && t.Before(p.End) {
			return true
		}
	}
	return false
}
