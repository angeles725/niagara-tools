package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_restart_readiness (#1227): what each writable proxy point would send to the field after a station restart. It
// depends on settings that sit in different places: the three write flags of the point's tuning policy, whether its
// device was saved as down, whether the writable has a Fallback, the saved inputs, and the driver. A null output writes
// nothing on Modbus, releases slot 16 on a prioritized BACnet object, and lets an NRIO output image restart at OFF and
// 0 V. A verdict from a closed list, from configuration and code reading, not measured (block 1481, Niagara 4.14.0.162).
// Read-only: one BQL per table (points, policies, devices, networks and, only when an NRIO driver is present, NRIO
// modules). The policy select is the one n4_station_health tuning=true reads. No plan, no token, nothing journaled.

const (
	rdyDefaultLimit = 50
	rdyNote         = "Every verdict is from configuration and code reading, not measured: no station or device was restarted. A saved " +
		"input of 'null' does not prove a null output: a link or a schedule can give an input a value after the start. LON, OPC and " +
		"nCloud points are reported as driver not covered."
	rdyLiveCheck = "Read on a 4.15.6.20 station (#1227): the columns proxyExt.tuningPolicyName, fallback, in1, in8, overrideExpiration and " +
		"health.down answer, a null StatusNumeric prints \" - {null}\", and the abstract control:ControlPoint select answers the " +
		"writable-only columns NULL for a point that is not writable. Not seen: enableCommLossDefaults, and the type nrio:NrioModule " +
		"(the lab has no NRIO module: the station answers HTTP 404 to it)."
)

// RestartReadiness is n4_restart_readiness.
func (t *Tools) RestartReadiness(args *pyjson.Object) (*pyjson.Object, error) {
	scopeArg := strArg(args, "scope", RootOrd)
	slot, err := bql.BaseSlot(scopeArg)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	r := &rdyRun{t: t, limit: intArg(args, "limit", rdyDefaultLimit), scope: bql.StationSlot + slot, notes: []any{}}
	if err := r.readTables(); err != nil {
		return nil, err
	}
	r.judgePoints()
	items := make([]*pyjson.Object, len(r.points))
	for i, p := range r.points {
		items[i] = p.view()
	}
	points := obj("status", notChecked, "reason", r.reasons["points"], "count", nil, "items", []any{})
	if r.reasons["points"] == "" {
		points = itemGroup(items, r.limit, r.cut)
	}
	t.recordRead("n4_restart_readiness", "scope", args, len(r.points))
	return obj("scope", scopeArg, "status", "ok", "points", points, "totals", r.totals(), "safe_state", r.safeState(),
		"not_checked", r.notChecked(), "notes", r.notes, "note", rdyNote, "live_check", rdyLiveCheck), nil
}

// notChecked is the tables that were not read, in the order they are read.
func (r *rdyRun) notChecked() []any {
	out := []any{}
	for _, table := range []string{"networks", "devices", "policies", "points", "nrio_modules"} {
		if r.reasons[table] != "" {
			out = append(out, table)
			r.notes = append(r.notes, fmt.Sprintf("%s not read (%s)", table, r.reasons[table]))
		}
	}
	return out
}
