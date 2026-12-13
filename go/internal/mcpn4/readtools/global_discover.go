package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_global_discover: one table of the whole station, every driver: networks, devices (with an
// address per driver) and the points of each device, from the queries n4_station_health reads plus
// the address columns. mode inventory (the default) is read-only and puts no traffic on a field
// network; mode discover is the write tool n4_global_discover_run (#1201), refused here.

const globalDiscoverBase = "station:|slot:/Drivers"

// GlobalDiscover is n4_global_discover.
func (t *Tools) GlobalDiscover(args *pyjson.Object) (*pyjson.Object, error) {
	switch mode := strArg(args, "mode", "inventory"); mode {
	case "inventory":
	case "discover":
		return nil, toolError("%s", gdDiscoverRefusal)
	default:
		return nil, toolError("mode must be inventory or discover, got %s", pyjson.StrRepr(mode))
	}
	base := strArg(args, "base", globalDiscoverBase)
	maxRows, timeout := intArg(args, "max_rows", bql.DefaultMaxRows), intArg(args, "timeout_s", 60)
	keyed, cut, rowCount := map[string][]*pyjson.Object{}, false, 0
	for _, q := range healthQueries {
		res, err := t.healthStatus(q, base, maxRows, timeout, 0)
		if err != nil {
			return nil, err
		}
		if res.rows == nil {
			return nil, toolError("the %s query failed: %s", q.section, cellText(res.section, "error"))
		}
		keyed[q.section], cut, rowCount = res.rows, cut || res.cut, rowCount+len(res.rows)
	}
	detail, detailNotes, err := t.detailRows(base, maxRows, timeout)
	if err != nil {
		return nil, err
	}
	var fieldDevices []*pyjson.Object
	for _, row := range keyed["devices"] {
		if !bql.IsLocalDevice(row) {
			fieldDevices = append(fieldDevices, row)
		}
	}
	addresses, err := t.deviceAddresses(fieldDevices, base, maxRows, timeout)
	if err != nil {
		return nil, err
	}
	inv := buildGlobalInventory(keyed, detail, addresses, intArg(args, "max_not_ok", defaultMaxBad), cut)
	out := obj("mode", "inventory", "field_traffic", false, "base", base, "networks", inv.networks, "devices", inv.devices,
		"points", inv.points, "coverage", inv.coverage, "totals", inv.totals, "truncated", cut)
	if cut {
		out.Set("totals_note", "a query was cut at max_rows: the totals and the lists are lower bounds")
	}
	notes := append([]string{gdNotesText}, detailNotes...)
	out.Set("notes", strs(notes))
	t.recordRead("n4_global_discover", "base", args, rowCount)
	return out, nil
}

// moduleOf is the module part of a type spec ("bacnet" of "bacnet:BacnetDevice").
func moduleOf(typ string) string {
	module, _, _ := strings.Cut(typ, ":")
	return module
}
