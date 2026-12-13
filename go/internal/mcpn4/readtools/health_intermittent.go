package readtools

import (
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The intermittent device of device_detail (#1226): a device that is up, neither down, in fault nor
// disabled, with proxy points in fault. It answers some requests and times out on others; a good answer
// resets the failure counter, so the station never marks it down, yet each timeout stalls the poll
// thread of its whole network. Built from the device and point rows the drivers section already read,
// so it sends nothing. The cause of a point's fault is not read: it is a lead from status only.
const (
	patternIntermittent = "intermittent"
	hintIntermittent    = "points in fault under a device that is up: it may answer some requests and time out on " +
		"others; check wiring, address and gateway (each timeout slows the whole trunk)"
	noteIntermittent = "intermittent is a lead from status only: the cause of a point's fault was not read, so " +
		"these points may be in fault for another reason"
)

// intermittentDevices is, per network path, the devices that are up with at least one proxy point in
// fault, in the order of the device rows: {device, fault_points, total_points}.
func intermittentDevices(networks []any, devices, points []*pyjson.Object) map[string][]any {
	nets := map[string]bool{}
	for _, n := range networks {
		nets[cellText(n.(*pyjson.Object), "network")] = true
	}
	type counts struct{ fault, total int }
	byDevice := map[string]*counts{}
	var order []string
	for _, row := range devices {
		path := cellText(row, "Slot Path")
		if ownerOf(nets, path) == "" || bql.IsLocalDevice(row) {
			continue
		}
		flags := statusFlags(cellText(row, bitsColumn)) // unknown is a category: a device whose status was not answered is not listed
		if len(driverCategories(flags, enabledCell(cellText(row, enabledColumn)), deviceCategories)) == 0 {
			byDevice[path], order = &counts{}, append(order, path)
		}
	}
	for _, row := range points {
		if !isProxyPoint(row) {
			continue
		}
		if c := byDevice[ownerOf(byDevice, cellText(row, "Slot Path"))]; c != nil {
			c.total++
			if slices.Contains(statusFlags(cellText(row, bitsColumn)), "fault") {
				c.fault++
			}
		}
	}
	out := map[string][]any{}
	for _, path := range order {
		if c := byDevice[path]; c.fault > 0 {
			net := ownerOf(nets, path)
			out[net] = append(out[net], obj("device", path, "fault_points", c.fault, "total_points", c.total))
		}
	}
	return out
}

// intermittentPattern is the pattern of a network with intermittent devices and no down pattern.
func intermittentPattern(intermittent, total int) *pyjson.Object {
	return obj("kind", patternIntermittent, "devices", intermittent, "total", total, "hint", hintIntermittent)
}
