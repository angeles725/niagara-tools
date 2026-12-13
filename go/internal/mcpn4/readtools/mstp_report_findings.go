package readtools

import (
	"fmt"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The findings of n4_mstp_report: what the settings alone prove, nothing the wire could add.

// mstpFindings lists the findings of the ports, then the one of the whole station.
func mstpFindings(ports []*mstpPort) []any {
	out := []any{}
	for _, p := range ports {
		if p.addr != nil && p.maxMaster != nil && *p.addr > *p.maxMaster {
			out = append(out, obj("finding", "station_mac_above_max_master", "severity", "error", "network", p.network, "port", p.name,
				"mstp_address", *p.addr, "max_master", *p.maxMaster, "text", fmt.Sprintf(textStationAbove, *p.addr, *p.maxMaster)))
		}
		if p.maxMaster != nil {
			if f := deviceAbove(p); f != nil {
				out = append(out, f)
			}
		}
		out = append(out, duplicates(p)...)
		for _, d := range p.differs {
			out = append(out, obj("finding", "slot_differs_from_coprocessor", "severity", "warning", "network", p.network,
				"port", p.name, "slot", lookup(d.(*pyjson.Object), "slot"), "slot_value", lookup(d.(*pyjson.Object), "slot_value"),
				"coprocessor_value", lookup(d.(*pyjson.Object), "coprocessor_value"), "text", lookup(d.(*pyjson.Object), "text")))
		}
	}
	if len(ports) > mstpMaxPorts {
		out = append(out, obj("finding", "mstp_ports_over_6", "severity", "warning", "ports", len(ports),
			"text", fmt.Sprintf(textOverSix, len(ports))))
	}
	return out
}

// deviceAbove is the information row for the devices of a port above the station's Max Master.
func deviceAbove(p *mstpPort) *pyjson.Object {
	var above []any
	for _, d := range p.devices {
		if d.mac > *p.maxMaster {
			above = append(above, obj("device", d.path, "mac", d.mac))
		}
	}
	if above == nil {
		return nil
	}
	return obj("finding", "device_mac_above_station_max_master", "severity", "info", "network", p.network, "port", p.name,
		"max_master", *p.maxMaster, "devices", above, "text", fmt.Sprintf(textDeviceAbove, len(above), *p.maxMaster))
}

// duplicates is one finding per MAC two or more devices of the port share.
func duplicates(p *mstpPort) []any {
	byMac := map[int][]any{}
	for _, d := range p.devices {
		byMac[d.mac] = append(byMac[d.mac], obj("device", d.path, "name", d.name))
	}
	macs := []int{}
	for mac, devs := range byMac {
		if len(devs) > 1 {
			macs = append(macs, mac)
		}
	}
	sort.Ints(macs)
	out := []any{}
	for _, mac := range macs {
		out = append(out, obj("finding", "duplicate_mac", "severity", "warning", "network", p.network, "port", p.name, "mac", mac,
			"devices", byMac[mac], "text", fmt.Sprintf(textDuplicate, len(byMac[mac]), mac)))
	}
	return out
}
