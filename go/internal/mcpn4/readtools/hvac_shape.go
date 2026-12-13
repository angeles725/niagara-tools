package readtools

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/hvac"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Single-history rules of n4_hvac_faults (#1231). A window or series with too little data is listed under
// insufficient_data with the reason, and the summary line says so: it is never reported as clean.

// checkHunting is rule hunting: each consecutive window of window_minutes (from the first record) in which the
// output moved over at least min_span and reversed direction at least min_reversals times, counting only changes
// larger than deadband.
func checkHunting(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	ss, nc, err := r.need(spec, "output_history")
	if nc != nil || err != nil {
		return nc, err
	}
	var items, gaps []any
	windows := hvac.Hunting(ss[0].samples, r.end, minutes(spec, "window_minutes"), num(spec, "min_span"),
		int(num(spec, "min_reversals")), num(spec, "deadband"))
	for _, w := range windows {
		win := obj("start", iso(w.Start), "end", iso(w.End), "minutes", roundTo(w.End.Sub(w.Start).Minutes(), 2))
		switch {
		case w.Insufficient != "":
			gaps = append(gaps, obj("window", win, "reason", w.Insufficient, "samples", w.Samples, "data_share", roundTo(w.DataShare, 3)))
		case w.Hunting:
			items = append(items, obj("fact", "hunting", "window", win, "span", roundTo(w.Span, 3), "reversals", w.Reversals, "samples", w.Samples))
		}
	}
	out := r.findings(items)
	out.Set("windows", len(windows))
	out.Set("insufficient_data", r.findings(gaps))
	return out, nil
}

// checkSetpointNeverResets is rule setpoint_never_resets: the whole period read, one finding or none, when the
// setpoint stayed within max_setpoint_span while the load moved over at least min_load_span.
func checkSetpointNeverResets(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	ss, nc, err := r.need(spec, "setpoint_history", "load_history")
	if nc != nil || err != nil {
		return nc, err
	}
	var gaps []any
	for i, k := range []string{"setpoint_history", "load_history"} {
		if len(ss[i].samples) == 0 {
			gaps = append(gaps, obj("reason", k+" "+ss[i].id+" has no records in the window"))
		}
	}
	var items []any
	if gaps == nil {
		sp, ld := hvac.Spread(ss[0].samples), hvac.Spread(ss[1].samples)
		if sp.Span() <= num(spec, "max_setpoint_span") && ld.Span() >= num(spec, "min_load_span") {
			items = append(items, obj("fact", "setpoint_never_resets", "setpoint", rangeObj(sp), "load", rangeObj(ld)))
		}
	}
	out := r.findings(items)
	out.Set("insufficient_data", r.findings(gaps))
	return out, nil
}

func rangeObj(g hvac.Range) *pyjson.Object {
	return obj("min", g.Min, "max", g.Max, "span", roundTo(g.Span(), 3), "samples", g.N)
}
