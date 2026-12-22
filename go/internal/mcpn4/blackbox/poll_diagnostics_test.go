package blackbox

// n4_poll_diagnostics (#1280): per driver network, the counters only the spy pages hold: the scan numbers of the
// tuning-policy page, the message counters of a basic or Modbus network page, the failing pingables of the monitor page.
// Read-only, a few GETs per network; a page that fails leaves that item not_checked and the rest unchanged.
// The fixtures are written from the page contents the issue records (the lab read of 2026-11-30 gave the scan numbers,
// the empty Device Transaction Info table and the base page only for monitor); the counter and device-table row names and
// the BACnet network are written from the code's own printing, not captured.

import (
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

const (
	pdModbus = "/Drivers/ModbusNet"
	pdDown   = "/Drivers/DisabledNet"
	pdBacnet = "/Drivers/BacnetNet"
)

func pdPage(tables ...string) boxstation.SpyPage {
	return boxstation.SpyPage{Body: []byte("<html><body>" + strings.Join(tables, "") + "</body></html>")}
}

// pdTable is a table with a title, an optional header and rows of cells.
func pdTable(title string, header []string, rows ...[]string) string {
	var b strings.Builder
	b.WriteString("<table><tr><th colspan='9'>" + title + "</th></tr>")
	if header != nil {
		b.WriteString("<tr><th>" + strings.Join(header, "</th><th>") + "</th></tr>")
	}
	for _, r := range rows {
		b.WriteString("<tr><td>" + strings.Join(r, "</td><td>") + "</td></tr>")
	}
	return b.String() + "</table>"
}

func pdBase() string {
	return pdTable("Properties", nil, []string{"status", "{ok}"}, []string{"enabled", "true"})
}

func pdScan(freq, count, last, points string) boxstation.SpyPage {
	return pdPage(pdTable("Tuning Policies", nil, []string{"scanFrequency", freq}, []string{"scanCount", count},
		[]string{"lastScanDuration", last}, []string{"proxyPointCount", points}),
		pdTable("Proxy Points", []string{"Id", "Path", "Type"}, []string{"1", "/Drivers/ModbusNet/Dev1/Temp", "ModbusProxyExt"}), pdBase())
}

// pdNetworkPage is a Modbus network page: the counters, then the device table.
func pdNetworkPage(sent, failed string, devices ...[]string) boxstation.SpyPage {
	return pdPage(pdTable("ModbusNet", nil, []string{"Comm", "ok"}, []string{"Total Sent Messages", sent},
		[]string{"Total Failed Messages (timeouts)", failed}, []string{"Total Received Messages", "116"},
		[]string{"Sent Messages per Second", "Infinity"}, []string{"Received Messages per Second", "NaN"}, []string{"CRC Errors", "2"}),
		pdTable("Device Transaction Info (Retries not counted)", []string{"Device", "No Response", "CRC", "LRC"}, devices...), pdBase())
}

func pdRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	routeOrds(sv, boxstation.OrdRoute{Needle: "from driver:DeviceNetwork", Body: []byte("Slot Path,Type\nslot:" + pdModbus + ",modbusAsync:ModbusAsyncNetwork\n" +
		"slot:" + pdDown + ",modbusAsync:ModbusAsyncNetwork\nslot:" + pdBacnet + ",bacnet:BacnetNetwork\n")})
	shxServeSpy(sv, spyNav+pdModbus+"/tuningPolicies", pdScan("20 seconds", "838", "0 ms", "225"))
	shxServeSpy(sv, spyNav+pdModbus, pdNetworkPage("120", "4", []string{"Dev1", "3", "1", "0"}, []string{"Dev2", "0", "0", "0"}))
	shxServeSpy(sv, spyNav+pdModbus+"/monitor", pdPage(pdTable("Pingables currently failing", []string{"Pingable", "Consecutive Ping Fails", "Current Status"},
		[]string{"Dev1", "3", "{down}"}), pdBase()))
	shxServeSpy(sv, spyNav+pdDown+"/tuningPolicies", pdScan("20 seconds", "0", "0 ms", "0"))
	shxServeSpy(sv, spyNav+pdDown, pdPage(pdTable("Device Transaction Info (Retries not counted)", []string{"Device", "No Response", "CRC", "LRC"}), pdBase()))
	shxServeSpy(sv, spyNav+pdDown+"/monitor", pdPage(pdBase())) // the base page only: no failing table
	shxServeSpy(sv, spyNav+pdBacnet+"/tuningPolicies", pdScan("10 seconds", "50", "3 ms", "40"))
	shxServeSpy(sv, spyNav+pdBacnet+"/monitor", pdPage(pdBase()))
	return r, sv
}

func pdNet(t *testing.T, out map[string]any, path string) map[string]any {
	t.Helper()
	for _, n := range objects(out["networks"]) {
		if n["network"] == path {
			return n
		}
	}
	t.Fatalf("no network %s in %s", path, jsonOf(t, out["networks"]))
	return nil
}

func TestPollDiagnosticsReadsScanCountersAndFailingPingablesOfAModbusNetwork(t *testing.T) {
	t.Parallel()
	r, sv := pdRig(t)
	out := r.Srv.OK("n4_poll_diagnostics", Args{"network": pdModbus})
	n := pdNet(t, out, pdModbus)
	if got := jsonOf(t, n["scan"]); got != `{"last_scan_duration":"0 ms","proxy_point_count":225,"scan_count":838,"scan_frequency":"20 seconds"}` {
		t.Errorf("scan %s", got)
	}
	want := `{"CRC Errors":2,"Received Messages per Second":null,"Sent Messages per Second":null,"Total Failed Messages (timeouts)":4,` +
		`"Total Received Messages":116,"Total Sent Messages":120}`
	if got := jsonOf(t, n["counters"]); got != want {
		t.Errorf("counters\n got %s\nwant %s", got, want)
	}
	devices := jsonOf(t, n["devices"])
	if !strings.Contains(devices, `"device":"Dev1"`) || !strings.Contains(devices, `"no_response":3`) || !strings.Contains(devices, `"crc":1`) || !strings.Contains(devices, `"lrc":0`) {
		t.Errorf("devices %s", devices)
	}
	if got := jsonOf(t, n["failing_pingables"]); got != `[{"consecutive_ping_fails":3,"pingable":"Dev1","status":"{down}"}]` {
		t.Errorf("failing_pingables %s", got)
	}
	if n["cumulative"] != true || out["window_s"] != float64(0) {
		t.Errorf("counters are cumulative since the last restart: %s", jsonOf(t, n))
	}
	reqs := shxSpyRequests(sv)
	if len(reqs) != 3 || len(ordRequests(sv)) != 1 {
		t.Errorf("only the network asked is read: %v and %d queries", reqs, len(ordRequests(sv)))
	}
}

func TestPollDiagnosticsDisabledNetworkGivesNullCountersWithANoteNeverZero(t *testing.T) {
	t.Parallel()
	r, _ := pdRig(t)
	n := pdNet(t, r.Srv.OK("n4_poll_diagnostics", Args{"network": pdDown}), pdDown)
	if n["counters"] != nil || !strings.Contains(jsonOf(t, n["notes"]), "prints no counters") {
		t.Errorf("a disabled network: %s", jsonOf(t, n))
	}
	if jsonOf(t, n["devices"]) != "[]" || jsonOf(t, n["failing_pingables"]) != "[]" {
		t.Errorf("devices %s failing %s", jsonOf(t, n["devices"]), jsonOf(t, n["failing_pingables"]))
	}
}

func TestPollDiagnosticsAForbiddenPageLeavesThatItemNotCheckedAndTheRestUnchanged(t *testing.T) {
	t.Parallel()
	r, sv := pdRig(t)
	shxServeSpy(sv, spyNav+pdModbus+"/tuningPolicies", boxstation.SpyPage{Status: 403})
	n := pdNet(t, r.Srv.OK("n4_poll_diagnostics", Args{"network": pdModbus}), pdModbus)
	nc, _ := n["not_checked"].(map[string]any)
	if n["scan"] != nil || !strings.Contains(jsonOf(t, nc["scan"]), "super user") {
		t.Errorf("scan %s not_checked %s", jsonOf(t, n["scan"]), jsonOf(t, n["not_checked"]))
	}
	if n["counters"] == nil || n["failing_pingables"] == nil {
		t.Errorf("the other items were read: %s", jsonOf(t, n))
	}
}

func TestPollDiagnosticsBacnetNetworkGivesTheScanAndFailingPingablesAndSaysThePollListsAreNotRead(t *testing.T) {
	t.Parallel()
	r, sv := pdRig(t)
	n := pdNet(t, r.Srv.OK("n4_poll_diagnostics", Args{"network": pdBacnet}), pdBacnet)
	if jsonOf(t, n["scan"]) == "null" || n["counters"] != nil {
		t.Errorf("bacnet %s", jsonOf(t, n))
	}
	if nc, _ := n["not_checked"].(map[string]any); !strings.Contains(jsonOf(t, nc["bacnet_poll_lists"]), "poll service") {
		t.Errorf("not_checked %s", jsonOf(t, n["not_checked"]))
	}
	if len(shxSpyRequests(sv)) != 2 {
		t.Errorf("requests %v: the network page is not read for BACnet", shxSpyRequests(sv))
	}
}

func TestPollDiagnosticsWithoutANetworkReadsEveryDriverNetworkAndRefusesAnUnknownOne(t *testing.T) {
	t.Parallel()
	r, sv := pdRig(t)
	out := r.Srv.OK("n4_poll_diagnostics", nil)
	if len(objects(out["networks"])) != 3 {
		t.Errorf("networks %s", jsonOf(t, out["networks"]))
	}
	if text := r.Srv.Err("n4_poll_diagnostics", Args{"network": "/Drivers/Nope"}); !strings.Contains(text, "/Drivers/Nope") {
		t.Errorf("refusal %q", text)
	}
	if text := r.Srv.Err("n4_poll_diagnostics", Args{"network": "Drivers"}); !strings.Contains(text, "network") {
		t.Errorf("refusal %q", text)
	}
	_ = sv
}

func TestPollDiagnosticsWindowReadsTwiceAndReturnsTheDifference(t *testing.T) {
	// serial: the page changes inside a 1 s window
	r, sv := pdRig(t)
	done := make(chan map[string]any, 1)
	go func() { done <- r.Srv.Call("n4_poll_diagnostics", Args{"network": pdModbus, "window_s": 1}).Structured }()
	testutil.Wait(20*time.Second, func() bool { return len(shxSpyRequests(sv)) >= 3 })
	shxServeSpy(sv, spyNav+pdModbus, pdNetworkPage("150", "9", []string{"Dev1", "7", "1", "0"}, []string{"Dev2", "0", "0", "0"}))
	var out map[string]any
	select {
	case out = <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("no reply")
	}
	if out == nil {
		t.Fatal("the call failed")
	}
	n := pdNet(t, out, pdModbus)
	delta, _ := n["counters_delta"].(map[string]any)
	if delta["Total Sent Messages"] != float64(30) || delta["Total Failed Messages (timeouts)"] != float64(5) || delta["Total Received Messages"] != float64(0) {
		t.Errorf("counters_delta %s", jsonOf(t, n["counters_delta"]))
	}
	if devices := jsonOf(t, n["devices_delta"]); !strings.Contains(devices, `"no_response":4`) {
		t.Errorf("devices_delta %s", devices)
	}
	if out["window_s"] != float64(1) {
		t.Errorf("window_s %v", out["window_s"])
	}
}
