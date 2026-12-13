package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_mstp_report: for each BACnet network and each MS/TP port, its address, Max Master, baud and
// devices, with the findings the settings alone can prove. Read-only: slot loads of the port
// components and one device query per network; nothing is written, invoked or journaled.

// MstpReport is n4_mstp_report.
func (t *Tools) MstpReport(args *pyjson.Object) (*pyjson.Object, error) {
	maxRows, timeout := intArg(args, "max_rows", bql.DefaultMaxRows), intArg(args, "timeout_s", 60)
	counters, window := boolArg(args, "counters", false), intArg(args, "window_s", 0)
	if window > 0 && !counters {
		return nil, toolError("window_s needs counters=true: it is the wait between the two readings of the Tokens counters")
	}
	networks, err := t.mstpNetworks(args, maxRows, timeout)
	if err != nil {
		return nil, err
	}
	entries, ports, notes := []any{}, []*mstpPort{}, []string{}
	for _, ord := range networks {
		entry, found, more, err := t.mstpNetwork(ord, maxRows, timeout, counters, window)
		if err != nil {
			return nil, err
		}
		entries, ports, notes = append(entries, entry), append(ports, found...), append(notes, more...)
	}
	out := obj("networks", entries, "ports_total", len(ports), "findings", mstpFindings(ports), "note", mstpNote,
		"device_rule", mstpRuleNote)
	if len(notes) > 0 {
		out.Set("notes", strs(dedupe(notes)))
	}
	t.recordRead("n4_mstp_report", "network", args, len(ports))
	return out, nil
}

// mstpNetworks is the ORD of the BACnet network asked for, or of every BACnet network below base.
func (t *Tools) mstpNetworks(args *pyjson.Object, maxRows, timeout int) ([]string, error) {
	if ord := strArg(args, "network", ""); ord != "" {
		if !strings.HasPrefix(ord, "station:") {
			return nil, toolError("network must be a station ORD such as %s, got %s", pyjson.StrRepr(RootOrd+"Drivers/BacnetNetwork"), pyjson.StrRepr(ord))
		}
		return []string{ord}, nil
	}
	columns, raw, _, _, err := t.query(strArg(args, "base", globalDiscoverBase), inventoryQueries[0][1], maxRows, timeout)
	if err != nil {
		return nil, err
	}
	rows, err := bql.ByPosition(columns, raw, inventoryColumns)
	if err != nil {
		return nil, toolError("networks query: %s", err.Error())
	}
	var out []string
	for _, row := range rows {
		if moduleOf(cellText(row, "Type")) == "bacnet" {
			out = append(out, "station:|"+cellText(row, "Slot Path"))
		}
	}
	return out, nil
}

// mstpNetwork reads the MS/TP ports of one BACnet network and the devices below it. A network with
// no MS/TP port has an empty list; a read that fails is a note and an empty list, never an error.
func (t *Tools) mstpNetwork(ord string, maxRows, timeout int, counters bool, window int) (*pyjson.Object, []*mstpPort, []string, error) {
	entry := obj("network", strings.TrimPrefix(ord, "station:|"), "ports", []any{}, "unassigned", []any{}, "devices_not_mstp", 0)
	ports, notes, err := t.mstpPorts(ord)
	if err != nil {
		return nil, nil, nil, err
	}
	devices, why, err := t.mstpDevices(ord, maxRows, timeout)
	if err != nil {
		return nil, nil, nil, err
	}
	if why != "" {
		notes = append(notes, fmt.Sprintf("the devices of %s could not be read (%s): the ports are listed without devices", ord, why))
	}
	unassigned, notMstp := placeDevices(ports, devices)
	list := make([]any, len(ports))
	for i, p := range ports {
		p.entry.Set("devices", p.deviceList())
		if counters {
			if err := t.addTokens(p, window); err != nil {
				return nil, nil, nil, err
			}
		}
		list[i] = p.entry
	}
	entry.Set("ports", list)
	entry.Set("unassigned", unassigned)
	entry.Set("devices_not_mstp", notMstp)
	return entry, ports, notes, nil
}

func dedupe(list []string) []string {
	seen, out := map[string]bool{}, []string{}
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
