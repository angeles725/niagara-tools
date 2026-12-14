package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_poll_diagnostics (#1280): per driver network, the numbers only the spy pages hold, one network at a time: the scan
// numbers of P/<network>/tuningPolicies, the message counters and the device transaction table of a basic or Modbus
// network page, and the failing pingables of P/<network>/monitor. Read-only: three GETs per network and one query to list
// the networks, a page that fails leaves its item not_checked and the rest unchanged. The BACnet poll service and device
// pages (poll lists per bucket, splitCount, pollTimeouts) are not read in this version: the port slot name below
// bacnetComm/network was not seen on a station.

const (
	pdNetworkQuery = "select slotPath, type from driver:DeviceNetwork"
	pdWindowMax    = 45 // seconds: inside the client's 60 s request limit with the reads
	pdNote         = "Counters are cumulative since the last restart of the station (or of the network), as the page prints them; " +
		"with window_s above 0 the network pages are read twice and counters_delta is the difference. A cell the page does not print is " +
		"null, NaN and Infinity are null, and a disabled network prints no counters: they are null, never 0. A 403 needs a super user."
	pdBacnetNote = "the BACnet poll service and device pages (poll lists per bucket, splitCount, pollTimeouts) are not read in this version: " +
		"the poll service page is bacnetComm/network/<port>/pollService (the port is ipPort on 4.15.6.20)"
)

// pdNetwork is a driver network the station listed: its escaped slot path and type.
type pdNetwork struct{ path, typ string }

func (n pdNetwork) bacnet() bool { return strings.Contains(strings.ToLower(n.typ), "bacnet") }

// PollDiagnostics is n4_poll_diagnostics.
func (t *Tools) PollDiagnostics(args *pyjson.Object) (*pyjson.Object, error) {
	want := ""
	if text := strArg(args, "network", ""); text != "" {
		slot, err := bql.BaseSlot(text)
		if err != nil {
			return nil, toolError("network must be a driver network ORD or slot path such as station:|slot:/Drivers/ModbusNet: %s", err.Error())
		}
		want = slot
	}
	window := intArg(args, "window_s", 0)
	if window < 0 || window > pdWindowMax {
		return nil, toolError("window_s must be 0 to %d, got %d", pdWindowMax, window)
	}
	nets, err := t.pdNetworks(want)
	if err != nil {
		return nil, err
	}
	run := &pdRun{t: t, limit: intArg(args, "limit", 50), timeout: intArg(args, "timeout_s", 60)}
	out := make([]any, 0, len(nets))
	for _, n := range nets {
		item, err := run.read(n)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if window > 0 {
		t.sleep(float64(window))
		for i, n := range nets {
			if err := run.second(n, out[i].(*pyjson.Object)); err != nil {
				return nil, err
			}
		}
	}
	t.recordRead("n4_poll_diagnostics", "network", args, len(out))
	return obj("networks", out, "window_s", window, "requests", run.requests+1, "note", pdNote), nil
}

// pdNetworks lists the driver networks (one query), only want when it is not empty.
func (t *Tools) pdNetworks(want string) ([]pdNetwork, error) {
	cols, raw, _, _, err := t.query(RootOrd, pdNetworkQuery, bql.MaxRowsLimit, 60)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(cols, raw, []string{"path", "type"})
	}
	if err != nil {
		return nil, err
	}
	var out []pdNetwork
	for _, r := range rows {
		path := strings.TrimPrefix(cellText(r, "path"), "slot:")
		if want == "" || path == want {
			out = append(out, pdNetwork{path, cellText(r, "type")})
		}
	}
	if want != "" && len(out) == 0 {
		return nil, toolError("%s is not a driver network of the station (select slotPath from driver:DeviceNetwork lists it)", want)
	}
	return out, nil
}

// pdRun is one call: the bounds and the count of spy reads.
type pdRun struct {
	t              *Tools
	limit, timeout int
	requests       int
	first          map[string]*pdCounters // the first read of each network's page, for the window
}

// read is the reply item of network n: its three pages.
func (r *pdRun) read(n pdNetwork) (*pyjson.Object, error) {
	item := obj("network", n.path, "type", n.typ, "cumulative", true)
	notChecked, notes := pyjson.NewObject(), []any{}
	scan, err := r.scan(n, notChecked)
	if err != nil {
		return nil, err
	}
	item.Set("scan", scan)
	counters, devices := any(nil), any(nil)
	if n.bacnet() {
		notChecked.Set("bacnet_poll_lists", pdBacnetNote)
	} else {
		c, err := r.counters(n, notChecked, &notes)
		if err != nil {
			return nil, err
		}
		counters, devices = c.reply(r.limit, &notes)
	}
	item.Set("counters", counters)
	item.Set("devices", devices)
	failing, err := r.failing(n, notChecked, &notes)
	if err != nil {
		return nil, err
	}
	item.Set("failing_pingables", failing)
	item.Set("not_checked", notChecked)
	item.Set("notes", notes)
	return item, nil
}

func pdWhy(reply *pyjson.Object, route string) string {
	switch status := strArg(reply, "status", ""); status {
	case "forbidden":
		return ptsForbid
	case spyNotFound:
		return fmt.Sprintf("no page at %s (this network type may not print it)", route)
	default:
		return fmt.Sprintf("the station answered %s for %s", status, route)
	}
}
