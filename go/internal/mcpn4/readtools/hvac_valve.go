package readtools

import (
	"math"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/hvac"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Valve and damper rules of n4_hvac_faults (#1232). They compare signals: a wrong sensor gives the same finding
// as a stuck or leaking actuator, so a finding is a lead.

// checkCommandFeedback is rule command_feedback_mismatch: feedback differing from the command by more than
// max_difference (a numeric pair), or disagreeing with it (a boolean pair, which needs no max_difference), for at
// least min_minutes. Both histories must be of the same kind; the tool learns it from the records.
func checkCommandFeedback(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	ss, nc, err := r.need(spec, "command_history", "feedback_history")
	if nc != nil || err != nil {
		return nc, err
	}
	kind, maxDiff := "numeric", 0.0
	switch {
	case ss[0].boolean() != ss[1].boolean():
		return nil, toolError("command_history is %s and feedback_history is %s: compare two histories of the same kind",
			kindOf(ss[0]), kindOf(ss[1]))
	case ss[0].boolean():
		kind = "boolean"
	case lookup(spec, "max_difference") == nil:
		return nil, toolError("command_feedback_mismatch on a numeric pair needs max_difference (%s and %s are not boolean)", ss[0].id, ss[1].id)
	default:
		maxDiff = num(spec, "max_difference")
	}
	ps := hvac.Find(hvacInputs(ss, 0), nil, hvac.Options{End: r.end}, func(_ time.Time, v []float64) (bool, float64) {
		if kind == "boolean" {
			return (v[0] > 0) != (v[1] > 0), 0
		}
		return math.Abs(v[0]-v[1]) > maxDiff, 0
	})
	items := periodItems("command_feedback_mismatch", ps, minutes(spec, "min_minutes"), "command", "feedback")
	for _, it := range items {
		it.(*pyjson.Object).Set("compared_as", kind)
	}
	return r.findings(items), nil
}

func kindOf(s *refrigSeries) string {
	if s.boolean() {
		return "boolean"
	}
	return "numeric"
}

// checkOutputAtLimit is rule output_at_limit: the output at or beyond at_least (or at_most) for min_minutes.
func checkOutputAtLimit(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	hi, lo := lookup(spec, "at_least") != nil, lookup(spec, "at_most") != nil
	if hi == lo {
		return nil, toolError("output_at_limit needs at_least or at_most, and not both")
	}
	limit := num(spec, "at_least")
	if lo {
		limit = num(spec, "at_most")
	}
	ps, _, nc, err := r.hvacPeriods(spec, []string{"output_history"}, nil, 0, func(_ time.Time, v []float64) (bool, float64) {
		return (hi && v[0] >= limit) || (lo && v[0] <= limit), 0
	})
	if nc != nil || err != nil {
		return nc, err
	}
	return r.findings(periodItems("output_at_limit", ps, minutes(spec, "min_minutes"), "output")), nil
}

// checkLeakWhenClosed is rule leak_when_closed: the valve at or under closed_at_most, past settle_minutes after
// closing, while the temperature across the coil still differed by more than max_delta, for at least min_minutes
// (and while the optional fan history is on). peak_delta is the largest difference seen.
func checkLeakWhenClosed(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	keys := []string{"command_history", "upstream_history", "downstream_history"}
	if pyStr(lookup(spec, "fan_history")) != "" {
		keys = append(keys, "fan_history")
	}
	ss, nc, err := r.need(spec, keys...)
	if nc != nil || err != nil {
		return nc, err
	}
	in := hvacInputs(ss, 0)
	closed := hvac.Settled(in[0], r.end, num(spec, "closed_at_most"), minutes(spec, "settle_minutes"))
	maxDelta := num(spec, "max_delta")
	ps := hvac.Find(in[:3], in[3:], hvac.Options{End: r.end, Extra: hvac.Starts(closed)}, func(t time.Time, v []float64) (bool, float64) {
		delta := math.Abs(v[2] - v[1])
		return hvac.Within(closed, t) && delta > maxDelta, delta
	})
	items := periodItems("leak_when_closed", ps, minutes(spec, "min_minutes"), "command", "upstream", "downstream")
	for i, p := range hvac.AtLeast(ps, minutes(spec, "min_minutes")) {
		items[i].(*pyjson.Object).Set("peak_delta", roundTo(p.Peak, 3))
	}
	return r.findings(items), nil
}
