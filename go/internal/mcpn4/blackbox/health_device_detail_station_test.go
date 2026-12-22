package blackbox

// n4_station_health drivers=true device_detail=true: each bad niagaraDriver:NiagaraStation gains the
// client connection facts and a cause class (#1224). A station-to-station link with a certificate
// problem fails silently; the cause is only on the connection (its lastFailureCause), which tells a
// certificate refusal from bad credentials or a dead network. One query over the connections,
// sent only when a bad NiagaraStation is listed.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// Four stations of the NiagaraNetwork are down (S1 to S4), one is up (S5), and a Modbus network has a
// down device (M1). S6 is down and has no row in the connection answer.
const (
	nsNetworksCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/NiagaraNetwork,NiagaraNetwork,niagaraDriver:NiagaraNetwork,0,true\n" +
		"slot:/Drivers/Rs485,Rs485,modbusAsync:ModbusAsyncNetwork,0,true\n"
	nsDevicesCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/NiagaraNetwork/S1,S1,niagaraDriver:NiagaraStation,4,true\n" +
		"slot:/Drivers/NiagaraNetwork/S2,S2,niagaraDriver:NiagaraStation,4,true\n" +
		"slot:/Drivers/NiagaraNetwork/S3,S3,niagaraDriver:NiagaraStation,4,true\n" +
		"slot:/Drivers/NiagaraNetwork/S4,S4,niagaraDriver:NiagaraStation,4,true\n" +
		"slot:/Drivers/NiagaraNetwork/S5,S5,niagaraDriver:NiagaraStation,0,true\n" +
		"slot:/Drivers/NiagaraNetwork/S6,S6,niagaraDriver:NiagaraStation,4,true\n" +
		"slot:/Drivers/Rs485/M1,M1,modbusAsync:ModbusAsyncDevice,4,true\n"
	nsPointsCSV = "Slot Path,Name,Type,Bits,Type\n"
	// The connection rows by position: slotPath, useFoxs, port, lastFailureTime, lastFailureCause,
	// retryPeriod, nextAttemptTime. S4's cause is not an answer; S5's connection is fine.
	nsConnCSV = "Slot Path,Use Foxs,Port,Last Failure Time,Last Failure Cause,Retry Period,Next Attempt Time\n" +
		"slot:/Drivers/NiagaraNetwork/S1/clientConnection,true,4911,17-Nov-26 9:00 AM CST,\"Certificate private key for exemption for host s1 has changed\",5m,17-Nov-26 9:05 AM CST\n" +
		"slot:/Drivers/NiagaraNetwork/S2/clientConnection,true,4911,17-Nov-26 9:00 AM CST,Authentication Failed,5m,17-Nov-26 9:05 AM CST\n" +
		"slot:/Drivers/NiagaraNetwork/S3/clientConnection,false,1911,17-Nov-26 9:00 AM CST,Connection refused,5m,null\n" +
		"slot:/Drivers/NiagaraNetwork/S4/clientConnection,false,1911,null,null,5m,null\n" +
		"slot:/Drivers/NiagaraNetwork/S5/clientConnection,true,4911,null,null,5m,null\n"
)

func nsRig(t *testing.T, conn string, connRoute bool) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxHealthRig(t)
	routes := []boxstation.OrdRoute{}
	if connRoute {
		routes = append(routes, boxstation.OrdRoute{Needle: "FoxClientConnection", Body: []byte(conn)})
	}
	routes = append(routes,
		boxstation.OrdRoute{Needle: "health.lastFailCause", Body: []byte("Slot Path,Type,Fault Cause,Last Ok Time,Last Fail Time,Last Fail Cause,Device Address,Address\n")},
		boxstation.OrdRoute{Needle: "serialPortConfig", Body: []byte("Slot Path,Port Name\n")},
		boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(nsNetworksCSV)},
		boxstation.OrdRoute{Needle: "driver:Device", Body: []byte(nsDevicesCSV)},
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte(nsPointsCSV)})
	routeOrds(sv, routes...)
	return r, sv
}

// nsStation is the devices_bad entry of station name in the NiagaraNetwork.
func nsStation(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	net := objects(shxSection(t, out, "drivers")["networks"])[0]
	for _, d := range objects(net["devices_bad"]) {
		if d["device"] == "slot:/Drivers/NiagaraNetwork/"+name {
			return d
		}
	}
	t.Fatalf("no bad station %s in %v", name, net["devices_bad"])
	return nil
}

func nsRequests(sv *boxstation.Servlets) (out []string) {
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "FoxClientConnection") {
			out = append(out, o)
		}
	}
	return out
}

func TestStationHealthDeviceDetailGivesTheClientConnectionAndTheCauseClassOfADownStation(t *testing.T) {
	t.Parallel()
	r, sv := nsRig(t, nsConnCSV, true)
	out := r0(r, Args{"drivers": true, "device_detail": true})
	for name, want := range map[string]struct {
		class any
		conn  map[string]any
	}{
		"S1": {"certificate", map[string]any{"use_foxs": true, "port": 4911.0, "last_failure_time": "17-Nov-26 9:00 AM CST",
			"last_failure_cause": "Certificate private key for exemption for host s1 has changed", "retry_period": "5m",
			"next_attempt_time": "17-Nov-26 9:05 AM CST"}},
		"S2": {"authentication", map[string]any{"use_foxs": true, "port": 4911.0, "last_failure_time": "17-Nov-26 9:00 AM CST",
			"last_failure_cause": "Authentication Failed", "retry_period": "5m", "next_attempt_time": "17-Nov-26 9:05 AM CST"}},
		"S3": {"unreachable", map[string]any{"use_foxs": false, "port": 1911.0, "last_failure_time": "17-Nov-26 9:00 AM CST",
			"last_failure_cause": "Connection refused", "retry_period": "5m", "next_attempt_time": nil}},
		"S4": {nil, map[string]any{"use_foxs": false, "port": 1911.0, "last_failure_time": nil, "last_failure_cause": nil,
			"retry_period": "5m", "next_attempt_time": nil}},
	} {
		d := nsStation(t, out, name)
		if d["cause_class"] != want.class || !reflect.DeepEqual(d["client_connection"], want.conn) {
			t.Errorf("%s: cause_class %v, client_connection %v", name, d["cause_class"], d["client_connection"])
		}
	}
	if reqs := nsRequests(sv); len(reqs) != 1 || !strings.Contains(reqs[0], "lastFailureCause") {
		t.Errorf("connection requests = %q, want one", reqs)
	}
}

func TestStationHealthDeviceDetailClassesAnUnknownCauseAsOtherKeepingTheText(t *testing.T) {
	t.Parallel()
	conn := strings.Replace(nsConnCSV, "Connection refused", "Something the table does not know", 1)
	r, _ := nsRig(t, conn, true)
	d := nsStation(t, r0(r, Args{"drivers": true, "device_detail": true}), "S3")
	cc, _ := d["client_connection"].(map[string]any)
	if d["cause_class"] != "other" || cc["last_failure_cause"] != "Something the table does not know" {
		t.Errorf("cause_class %v, client_connection %v", d["cause_class"], d["client_connection"])
	}
}

func TestStationHealthDeviceDetailClassesTheTimeoutAndNoRouteTextsAsUnreachable(t *testing.T) {
	t.Parallel()
	for _, cause := range []string{"Connection timed out", "No route to host", "Read timeout"} {
		r, _ := nsRig(t, strings.Replace(nsConnCSV, "Connection refused", cause, 1), true)
		d := nsStation(t, r0(r, Args{"drivers": true, "device_detail": true}), "S3")
		if d["cause_class"] != "unreachable" {
			t.Errorf("%q: cause_class %v", cause, d["cause_class"])
		}
	}
}

func TestStationHealthDeviceDetailLeavesAStationWithoutAConnectionRowNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := nsRig(t, nsConnCSV, true)
	drivers := shxSection(t, r0(r, Args{"drivers": true, "device_detail": true}), "drivers")
	d := nsStation(t, map[string]any{"drivers": drivers}, "S6")
	if v, has := d["client_connection"]; !has || v != nil || d["cause_class"] != nil {
		t.Errorf("S6: client_connection %v (present %v), cause_class %v", v, has, d["cause_class"])
	}
	if note, _ := drivers["device_detail_note"].(string); !strings.Contains(note, "no client connection row answered for slot:/Drivers/NiagaraNetwork/S6") {
		t.Errorf("device_detail_note = %q", note)
	}
}

func TestStationHealthDeviceDetailFailedConnectionQueryIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := nsRig(t, "", false) // the station answers 404
	drivers := shxSection(t, r0(r, Args{"drivers": true, "device_detail": true}), "drivers")
	d := nsStation(t, map[string]any{"drivers": drivers}, "S1")
	if v, has := d["client_connection"]; !has || v != nil || d["cause_class"] != nil {
		t.Errorf("S1: client_connection %v (present %v), cause_class %v", v, has, d["cause_class"])
	}
	if note, _ := drivers["device_detail_note"].(string); !strings.Contains(note, "client connection query failed") {
		t.Errorf("device_detail_note = %q", note)
	}
}

func TestStationHealthClientConnectionIsReadOnlyWhenABadNiagaraStationIsListed(t *testing.T) {
	t.Parallel()
	r, sv := nsRig(t, nsConnCSV, true)
	r0(r, Args{"drivers": true})
	r0(r, Args{"drivers": true, "device_detail": false})
	if reqs := nsRequests(sv); len(reqs) != 0 {
		t.Errorf("a call without device_detail read the connections: %q", reqs)
	}
	// no bad NiagaraStation: only the Modbus device is down
	r2, sv2 := ddRig(t, ddDetailCSV, ddPortsCSV)
	d := objects(objects(shxSection(t, r0(r2, Args{"drivers": true, "device_detail": true}), "drivers")["networks"])[0]["devices_bad"])[0]
	if _, has := d["client_connection"]; has || len(nsRequests(sv2)) != 0 {
		t.Errorf("a non-station device has client_connection, or the connections were read: %v %q", d, nsRequests(sv2))
	}
}
