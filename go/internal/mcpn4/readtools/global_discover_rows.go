package readtools

import (
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// globalInventory is the lists and totals of n4_global_discover.
type globalInventory struct {
	networks, devices, points, coverage []any
	totals                              *pyjson.Object
}

// devicePoints is what was counted below one device.
type devicePoints struct {
	total, notOkCount int
	byFlag            map[string]int
	notOk             []any
}

// buildGlobalInventory joins the rows of the three status queries, the detail rows and the
// addresses: each device and point goes to the deepest network or device above it, the built-in
// local device is flagged and counted nowhere.
func buildGlobalInventory(keyed map[string][]*pyjson.Object, detail map[string]detailRow, addresses map[string]addrResult,
	maxNotOk int, cut bool) globalInventory {
	nets, order := map[string]*pyjson.Object{}, []string{}
	types := map[string]*pyjson.Object{}
	var typeOrder []string
	for _, row := range keyed["networks"] {
		path, typ := cellText(row, "Slot Path"), cellText(row, "Type")
		if _, seen := nets[path]; seen || path == "" {
			continue
		}
		info := discoveryOf(typ)
		nets[path] = obj("network", path, "name", cellText(row, "Name"), "type", typ,
			"status", strs(statusFlags(cellText(row, bitsColumn))), "enabled", enabledCell(cellText(row, enabledColumn)),
			"devices", 0, "points", 0, "discovery", obj("class", info.class, "reason", info.reason))
		order = append(order, path)
		if _, ok := types[typ]; !ok {
			types[typ] = obj("type", typ, "networks", 0, "discovery", info.class, "text", info.coverage)
			typeOrder = append(typeOrder, typ)
		}
		bump(types[typ], "networks")
	}
	inv := globalInventory{devices: []any{}, points: []any{}}
	devicePaths := map[string]bool{}
	deviceNet := map[string]string{}
	totalDevices := 0
	for _, row := range keyed["devices"] {
		path := cellText(row, "Slot Path")
		netPath := ownerOf(nets, path)
		isLocal := bql.IsLocalDevice(row)
		d := detail[path]
		a := addresses[path]
		entry := obj("network", nilIfEmpty(netPath), "path", path, "name", cellText(row, "Name"), "type", cellText(row, "Type"),
			"status", strs(statusFlags(cellText(row, bitsColumn))), "enabled", enabledCell(cellText(row, enabledColumn)),
			"local_device", isLocal, "fault_cause", d.faultCause, "last_ok", d.lastOk, "last_fail", d.lastFail,
			"last_fail_cause", d.lastFailCause, "point_count", 0, "address", a.addr, "address_note", a.note)
		if isLocal {
			entry.Set("address", nil)
			entry.Set("address_note", nil)
		} else {
			devicePaths[path], deviceNet[path] = true, netPath
			totalDevices++
			if n := nets[netPath]; n != nil {
				bump(n, "devices")
			}
		}
		inv.devices = append(inv.devices, entry)
	}
	byDevice, devOrder, totalPoints := map[string]*devicePoints{}, []string{}, 0
	for _, row := range keyed["points"] {
		path := cellText(row, "Slot Path")
		dev := ownerOf(devicePaths, path)
		if dev == "" {
			continue
		}
		p := byDevice[dev]
		if p == nil {
			p = &devicePoints{byFlag: map[string]int{}}
			byDevice[dev] = p
			devOrder = append(devOrder, dev)
		}
		p.add(row, path, maxNotOk)
		totalPoints++
		if n := nets[deviceNet[dev]]; n != nil {
			bump(n, "points")
		}
	}
	for _, e := range inv.devices {
		entry := e.(*pyjson.Object)
		if p := byDevice[cellText(entry, "path")]; p != nil {
			entry.Set("point_count", p.total)
		}
	}
	for _, dev := range devOrder {
		p := byDevice[dev]
		inv.points = append(inv.points, obj("device", dev, "total", p.total, "by_flag", flagCounts(p.byFlag),
			"not_ok_count", p.notOkCount, "not_ok", p.notOk, "not_ok_truncated", p.notOkCount > len(p.notOk)))
	}
	for _, path := range order {
		inv.networks = append(inv.networks, nets[path])
	}
	for _, typ := range typeOrder {
		inv.coverage = append(inv.coverage, types[typ])
	}
	inv.totals = obj("networks", len(order), "devices", totalDevices, "points", totalPoints, "truncated", cut)
	return inv
}

// add counts one point row below its device.
func (p *devicePoints) add(row *pyjson.Object, path string, maxNotOk int) {
	p.total++
	flags := statusFlags(cellText(row, bitsColumn))
	for _, f := range flags {
		p.byFlag[f]++
	}
	if len(flags) == 0 || (len(flags) == 1 && flags[0] == nullFlag) {
		return
	}
	if p.notOkCount++; len(p.notOk) < maxNotOk {
		p.notOk = append(p.notOk, obj("path", path, "flags", strs(slices.Clone(flags))))
	}
}

// discoveryOf is what a network type can discover.
func discoveryOf(typ string) discoveryInfo {
	if info, ok := discoveryByModule[moduleOf(typ)]; ok {
		return info
	}
	return discoveryNoneInfo
}
