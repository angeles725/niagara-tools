package writeops

import "math"

// numberTolerance is the relative and absolute slack of a numeric read-back: a station keeps a Double in a float32
// (or rounds it for a facet) and reports 21.100000381 for a written 21.1, which is the value written, not a mismatch.
const numberTolerance = 1e-6

// closeNumbers reports whether a read-back number equals the requested one within numberTolerance:
// |a-b| <= 1e-6 * max(1, |a|, |b|). Equal infinities match; a NaN matches nothing.
func closeNumbers(a, b float64) bool {
	if a == b {
		return true
	}
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return false
	}
	return math.Abs(a-b) <= numberTolerance*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}
