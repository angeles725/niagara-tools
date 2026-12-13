package readtools

import (
	"math"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/hvac"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Economizer rules of n4_hvac_faults (#1230). Both read signals only: a sensor that reads wrong gives the same
// finding as a stuck damper. max_gap_minutes (optional, applies to every history of the rule) stops a sample
// holding after that long, so a period breaks at a gap instead of bridging it; unset, a sample holds until the next.

// checkEconomizerNotUsed is rule economizer_not_used: outdoor air below oat_below and the outdoor-air damper at or
// under damper_at_most_pct for at least min_minutes, while the optional cooling and occupied histories are on.
func checkEconomizerNotUsed(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	below, atMost := num(spec, "oat_below"), num(spec, "damper_at_most_pct")
	ps, _, nc, err := r.hvacPeriods(spec, []string{"damper_history", "oat_history"}, []string{"cooling_history", "occupied_history"},
		minutes(spec, "max_gap_minutes"),
		func(_ time.Time, v []float64) (bool, float64) { return v[1] < below && v[0] <= atMost, 0 })
	if nc != nil || err != nil {
		return nc, err
	}
	return r.findings(periodItems("economizer_not_used", ps, minutes(spec, "min_minutes"), "damper", "oat")), nil
}

// checkMixedAirOutOfRange is rule mixed_air_out_of_range: mixed air below the lower, or above the higher, of
// return and outdoor air by more than tolerance, for at least min_minutes, while the optional fan history is on.
// max_excess is the largest distance beyond the range of the two sources (before the tolerance).
func checkMixedAirOutOfRange(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	tol := num(spec, "tolerance")
	ps, _, nc, err := r.hvacPeriods(spec, []string{"mat_history", "rat_history", "oat_history"}, []string{"fan_history"},
		minutes(spec, "max_gap_minutes"),
		func(_ time.Time, v []float64) (bool, float64) {
			excess := math.Max(math.Min(v[1], v[2])-v[0], v[0]-math.Max(v[1], v[2]))
			return excess > tol, excess
		})
	if nc != nil || err != nil {
		return nc, err
	}
	items := periodItems("mixed_air_out_of_range", ps, minutes(spec, "min_minutes"), "mat", "rat", "oat")
	for i, p := range hvac.AtLeast(ps, minutes(spec, "min_minutes")) {
		items[i].(*pyjson.Object).Set("max_excess", roundTo(p.Peak, 3))
	}
	return r.findings(items), nil
}
