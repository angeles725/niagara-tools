package readtools

import (
	"sort"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The devices of n4_mstp_report: one query over the network, the address of each parsed as
// <network number>:<MAC as hex octets> (the form n4_discover_devices compares), and placed on the port
// whose networkNumber is that network number. Only a one-octet MAC is an MS/TP one.

// mstpDevice is a BACnet device with a one-octet MAC.
type mstpDevice struct {
	path, name  string
	netNum, mac int
}

// mstpDevices is the device rows of the network (the built-in local device left out), or why they
// could not be read; err is only an error that fails the whole call.
func (t *Tools) mstpDevices(netOrd string, maxRows, timeout int) ([]mstpDevice, string, error) {
	columns, raw, _, _, err := t.query(netOrd, mstpDevicesQ, maxRows, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, mstpDeviceColumns)
	}
	if err != nil {
		section, err := t.sectionError(err)
		if err != nil {
			return nil, "", err
		}
		return nil, cellText(section, "error"), nil
	}
	var out []mstpDevice
	for _, row := range rows {
		if bql.IsLocalDevice(row) {
			continue
		}
		d := mstpDevice{path: cellText(row, "Slot Path"), name: cellText(row, "Name"), mac: -1}
		d.netNum, d.mac = parseMstpAddress(cellText(row, "Address"))
		out = append(out, d)
	}
	return out, "", nil
}

// parseMstpAddress is the network number and MAC of a "net:mac" address text; the MAC is -1 when it
// is not exactly one hex octet (a BACnet/IP address, or text of another form), the network number
// -1 when there is none.
func parseMstpAddress(text string) (netNum, mac int) {
	net, rest, ok := strings.Cut(strings.TrimSpace(text), ":")
	netNum, mac = -1, -1
	if !ok {
		return netNum, mac
	}
	if n, err := strconv.Atoi(strings.TrimSpace(net)); err == nil {
		netNum = n
	}
	octet := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(rest)), "0x")
	if len(octet) == 2 {
		if v, err := strconv.ParseUint(octet, 16, 8); err == nil {
			mac = int(v)
		}
	}
	return netNum, mac
}

// placeDevices puts each device on the port of its network number; a one-octet MAC no port takes is
// unassigned, a device without one is counted apart (not an MS/TP address).
func placeDevices(ports []*mstpPort, devices []mstpDevice) (unassigned []any, notMstp int) {
	unassigned = []any{}
	for _, d := range devices {
		if d.mac < 0 {
			notMstp++
			continue
		}
		placed := false
		for _, p := range ports {
			if p.netNum != nil && *p.netNum == d.netNum {
				p.devices, placed = append(p.devices, d), true
				break
			}
		}
		if !placed {
			unassigned = append(unassigned, obj("device", d.path, "name", d.name, "network_number", nilNeg(d.netNum), "mac", d.mac))
		}
	}
	return unassigned, notMstp
}

func nilNeg(n int) any {
	if n < 0 {
		return nil
	}
	return n
}

// deviceList is the port's devices by MAC.
func (p *mstpPort) deviceList() []any {
	sort.SliceStable(p.devices, func(i, j int) bool { return p.devices[i].mac < p.devices[j].mac })
	out := make([]any, len(p.devices))
	for i, d := range p.devices {
		out[i] = obj("device", d.path, "name", d.name, "mac", d.mac)
	}
	return out
}
