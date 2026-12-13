package readtools

import (
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// checkSimultaneousHeatCool is rule simultaneous_heat_cool: both signals above min_open_pct, for at least
// min_minutes, while the optional fan and occupied histories are on (above 0).
func checkSimultaneousHeatCool(r *refrigRun, spec *pyjson.Object) (*pyjson.Object, error) {
	open := num(spec, "min_open_pct")
	ps, _, nc, err := r.hvacPeriods(spec, []string{"heating_history", "cooling_history"}, []string{"fan_history", "occupied_history"}, 0,
		func(_ time.Time, v []float64) (bool, float64) { return v[0] > open && v[1] > open, 0 })
	if nc != nil || err != nil {
		return nc, err
	}
	return r.findings(periodItems("simultaneous_heat_cool", ps, minutes(spec, "min_minutes"), "heating", "cooling")), nil
}
