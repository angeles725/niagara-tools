package hvac

import (
	"math"
	"strconv"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/refrig"
)

// Window is one stretch of an output checked for hunting: its span (highest minus lowest value), the direction
// reversals larger than the deadband and the samples in it (the value in force at its start counts as one).
// Hunting is set when both reach their thresholds. Insufficient is why the window could not be judged ("" when it was).
type Window struct {
	Start, End   time.Time
	Span         float64
	Reversals    int
	Samples      int
	DataShare    float64
	Hunting      bool
	Insufficient string
}

// Hunting cuts the series into consecutive windows of the given length from its first sample and judges each:
// hunting when the output moved over at least minSpan and changed direction at least minReversals times, counting
// only changes larger than deadband. A window that runs past end, or holds fewer samples than minReversals+2
// (the least that can show that many reversals), is insufficient: never reported as clean.
func Hunting(s refrig.Series, end time.Time, window time.Duration, minSpan float64, minReversals int, deadband float64) []Window {
	var out []Window
	if len(s) == 0 || window <= 0 {
		return out
	}
	for ws := s[0].T; ws.Before(end); ws = ws.Add(window) {
		w := Window{Start: ws, End: ws.Add(window), DataShare: 1}
		if w.End.After(end) {
			w.DataShare = float64(end.Sub(ws)) / float64(window)
			w.Insufficient = "the window ends after the end of the period read"
			out = append(out, w)
			continue
		}
		var vals []float64
		if v, ok := refrig.At(s, ws); ok {
			vals = append(vals, v)
		}
		for _, x := range s {
			if x.T.After(ws) && x.T.Before(w.End) {
				vals = append(vals, x.V)
			}
		}
		w.Samples = len(vals)
		if need := minReversals + 2; w.Samples < need {
			w.Insufficient = strconv.Itoa(w.Samples) + " samples, fewer than the " + strconv.Itoa(need) + " that " +
				strconv.Itoa(minReversals) + " reversals need"
			out = append(out, w)
			continue
		}
		lo, hi := vals[0], vals[0]
		for _, v := range vals {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
		w.Span, w.Reversals = hi-lo, Reversals(vals, deadband)
		w.Hunting = w.Span >= minSpan && w.Reversals >= minReversals
		out = append(out, w)
	}
	return out
}

// Reversals counts the changes of direction of vals, ignoring any move of deadband or less from the last
// turning value (noise under the deadband is no reversal).
func Reversals(vals []float64, deadband float64) int {
	if len(vals) == 0 {
		return 0
	}
	anchor, dir, n := vals[0], 0, 0
	for _, v := range vals[1:] {
		d := v - anchor
		if math.Abs(d) <= deadband {
			continue
		}
		next := 1
		if d < 0 {
			next = -1
		}
		if dir != 0 && next != dir {
			n++
		}
		dir, anchor = next, v
	}
	return n
}

// Range is the lowest and highest value of a series and its sample count.
type Range struct {
	Min, Max float64
	N        int
}

// Span is Max - Min.
func (r Range) Span() float64 { return r.Max - r.Min }

// Spread is the Range of s; N is 0 for an empty series.
func Spread(s refrig.Series) Range {
	var r Range
	for i, x := range s {
		if i == 0 || x.V < r.Min {
			r.Min = x.V
		}
		if i == 0 || x.V > r.Max {
			r.Max = x.V
		}
		r.N++
	}
	return r
}
