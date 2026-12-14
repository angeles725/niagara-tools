package readtools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// mstpPort is one MS/TP port: its reply entry and the numbers the findings compare.
type mstpPort struct {
	network, name, path     string
	netNum, addr, maxMaster *int
	maxInfoFrames           *int
	differs                 []any // slot_differs_from_coprocessor rows (counters option)
	devices                 []mstpDevice
	entry                   *pyjson.Object
	nodes                   *pyjson.Object // the load below the ports folder, defaults added
}

var baudRate = regexp.MustCompile(`^baud_(\d+)$`)

// mstpPorts reads every MS/TP port of the network: the components below bacnetComm/network whose
// link layer is an MS/TP one. A child with no link (the router table, the routing slots) is not a port. A load that fails (no bacnetComm, a refusal) is a note and no ports.
func (t *Tools) mstpPorts(netOrd string) ([]*mstpPort, []string, error) {
	nodes, _, err := t.timedLoad(netOrd+mstpPortsRoot, 3)
	if err != nil {
		section, err := t.sectionError(err)
		if err != nil {
			return nil, nil, err
		}
		return nil, []string{fmt.Sprintf("the ports of %s could not be read (%s): no MS/TP port is listed", netOrd, cellText(section, "error"))}, nil
	}
	var paths []string
	var found []*mstpPort
	for _, name := range box.Children(nodes, "").Keys() {
		link := box.Node(nodes, name+"/link") // nil for a child that is no port: routerTable, routingEnabled...
		if link == nil {
			continue
		}
		if typ, _ := lookup(link, "t").(string); strings.Contains(typ, "Mstp") {
			found = append(found, &mstpPort{network: netOrd, name: name, path: name})
			paths = append(paths, name, name+"/link")
		}
	}
	d := t.withDefaults(nodes, paths)
	for _, p := range found {
		p.nodes = d.nodes
		p.read()
	}
	return found, append([]string{}, d.notes...), nil
}

// read fills the entry from the port and link slots; a slot the station did not answer is null
// with a note in the entry.
func (p *mstpPort) read() []string {
	link := box.Children(p.nodes, p.path+"/link")
	port := box.Children(p.nodes, p.path)
	var notes []string
	text := func(kids *pyjson.Object, slot string) any {
		v := box.ChildValue(kids, slot, nil)
		if v == nil {
			notes = append(notes, fmt.Sprintf("%s: slot %s was not answered by the station: null", p.name, slot))
			return nil
		}
		return pyjson.Str(v)
	}
	number := func(kids *pyjson.Object, slot string) (*int, any) {
		s, _ := text(kids, slot).(string)
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return nil, nil
		}
		return &n, n
	}
	var addr, maxMaster, netNum any
	p.addr, addr = number(link, "mstpAddress")
	p.maxMaster, maxMaster = number(link, "maxMaster")
	p.netNum, netNum = number(port, "networkNumber")
	var frames any
	p.maxInfoFrames, frames = number(link, "maxInfoFrames")
	_, trunk := number(link, "mstpTrunk")
	_, throttle := number(link, "txThrottle")
	baud := text(link, "baudRate")
	var bps any
	if s, ok := baud.(string); ok {
		if m := baudRate.FindStringSubmatch(s); m != nil {
			bps, _ = strconv.Atoi(m[1])
		}
	}
	flags, _ := box.StatusFlags(box.ChildValue(port, "status", "0"))
	var fault any
	if s := pyjson.Str(box.ChildValue(port, "faultCause", "")); s != "" {
		fault = s
	}
	p.entry = obj("network", p.network, "port", p.name, "port_name", text(link, "portName"), "trunk", trunk,
		"baud", baud, "baud_bps", bps, "mstp_address", addr, "max_master", maxMaster, "max_info_frames", frames,
		"usage_timeout", text(link, "usageTimeout"), "tx_throttle", throttle, "network_number", netNum,
		"status", strs(flags), "fault_cause", fault, "notes", strs(notes))
	return nil
}
