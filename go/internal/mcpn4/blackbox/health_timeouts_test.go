package blackbox

// n4_station_health drivers=true: a timeouts entry per network (#1216). When a device stops answering,
// the poll thread of its network waits for the timeout on every try, and every poll bucket of the network
// waits with it. The slots that decide it are read (at most one query per network type present) and the
// cost of one unanswered request and of one dead device is computed from them, never measured.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// A serial Modbus, a Modbus TCP, a BACnet and a Niagara network (whose timeout slots are not read).
const (
	toNetworksCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/Rs485,Rs485,modbusAsync:ModbusAsyncNetwork,0,true\n" +
		"slot:/Drivers/Tcp,Tcp,modbusTcp:ModbusTcpNetwork,0,true\n" +
		"slot:/Drivers/Bacnet,Bacnet,bacnet:BacnetNetwork,0,true\n" +
		"slot:/Drivers/Niagara,Niagara,niagaraDriver:NiagaraNetwork,0,true\n"
	toBasicHeader = "Slot Path,Retry Count,Response Timeout,Max Fails Until Device Down,Inter Message Delay\n"
	// The values of a serial Modbus network at its defaults: one retry, a 1000 ms timeout, down at the third miss.
	toSerialRows = toBasicHeader + "slot:/Drivers/Rs485,1,1000,2,0\n"
	// Modbus TCP: a 2000 ms timeout and no inter message delay slot (an empty cell).
	toTcpRows = toBasicHeader + "slot:/Drivers/Tcp,1,2000,2,\n"
	// The figures of a local BACnet device that give 12 s.
	toBacnetRows = "Slot Path,Apdu Timeout,Number Of Apdu Retries\nslot:/Drivers/Bacnet/localDevice,3000,3\n"
)

func toRig(t *testing.T, serial, tcp, bacnet string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxHealthRig(t)
	routes := []boxstation.OrdRoute{}
	for _, q := range [][2]string{{"from modbusAsync:ModbusAsyncNetwork", serial}, {"from modbusTcp:ModbusTcpNetwork", tcp},
		{"from bacnet:LocalBacnetDevice", bacnet}} {
		if q[1] != "" {
			routes = append(routes, boxstation.OrdRoute{Needle: q[0], Body: []byte(q[1])})
		}
	}
	routes = append(routes, boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(toNetworksCSV)},
		boxstation.OrdRoute{Needle: "driver:Device", Body: []byte("Slot Path,Name,Type,Bits,Enabled\n")},
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path,Name,Type,Bits,Type\n")})
	routeOrds(sv, routes...)
	return r, sv
}

func toNet(t *testing.T, out map[string]any, i int) map[string]any {
	t.Helper()
	return objects(shxSection(t, out, "drivers")["networks"])[i]
}

func toTimeouts(t *testing.T, net map[string]any) map[string]any {
	t.Helper()
	m, ok := net["timeouts"].(map[string]any)
	if !ok {
		t.Fatalf("timeouts = %v (note %v)", net["timeouts"], net["timeouts_note"])
	}
	return m
}

func toComputed(t *testing.T, net map[string]any) map[string]any {
	t.Helper()
	m, _ := toTimeouts(t, net)["computed"].(map[string]any)
	return m
}

func TestStationHealthTimeoutsComputesTheCostOfAnUnansweredRequestAtTheDefaults(t *testing.T) {
	t.Parallel()
	r, _ := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	out := r0(r, Args{"drivers": true})
	for i, want := range []map[string]any{
		{"one_unanswered_request_s": 2.0, "until_device_down_s": 6.0},
		{"one_unanswered_request_s": 4.0, "until_device_down_s": 12.0},
		{"one_unanswered_request_s": 12.0, "until_device_down_s": nil},
	} {
		if got := toComputed(t, toNet(t, out, i)); !reflect.DeepEqual(got, want) {
			t.Errorf("network %d computed = %v, want %v", i, got, want)
		}
	}
	serial := toTimeouts(t, toNet(t, out, 0))
	wantRead := map[string]any{"retry_count": 1.0, "response_timeout": "1000", "response_timeout_ms": 1000.0,
		"max_fails_until_device_down": 2.0, "inter_message_delay": "0", "inter_message_delay_ms": 0.0}
	if !reflect.DeepEqual(serial["read"], wantRead) {
		t.Errorf("serial read = %v, want %v", serial["read"], wantRead)
	}
	if basis, _ := serial["basis"].(string); !strings.Contains(basis, "computed from configuration, not measured") {
		t.Errorf("basis = %q", serial["basis"])
	}
	bacnet := toTimeouts(t, toNet(t, out, 2))
	if want := map[string]any{"apdu_timeout": "3000", "apdu_timeout_ms": 3000.0, "number_of_apdu_retries": 3.0}; !reflect.DeepEqual(bacnet["read"], want) {
		t.Errorf("bacnet read = %v, want %v", bacnet["read"], want)
	}
}

// A slot the type does not have (an empty cell) is null and what needs it is null, never a guess.
func TestStationHealthTimeoutsLeavesASlotTheTypeLacksNull(t *testing.T) {
	t.Parallel()
	r, _ := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	tcp := toTimeouts(t, toNet(t, r0(r, Args{"drivers": true}), 1))
	read, _ := tcp["read"].(map[string]any)
	if v, has := read["inter_message_delay_ms"]; !has || v != nil {
		t.Errorf("inter_message_delay_ms = %v (present %v), want null", v, has)
	}
	if read["response_timeout_ms"] != 2000.0 {
		t.Errorf("read = %v", read)
	}
	r2, _ := toRig(t, toBasicHeader+"slot:/Drivers/Rs485,1,soon,2,0\n", toTcpRows, toBacnetRows)
	serial := toTimeouts(t, toNet(t, r0(r2, Args{"drivers": true}), 0))
	c, _ := serial["computed"].(map[string]any)
	if c["one_unanswered_request_s"] != nil || c["until_device_down_s"] != nil || serial["read"].(map[string]any)["response_timeout_ms"] != nil {
		t.Errorf("a timeout the station gave as text that is no duration is not a figure: %v", serial)
	}
}

func TestStationHealthTimeoutsOfANetworkTypeWhoseSlotsAreNotReadIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	n := toNet(t, r0(r, Args{"drivers": true}), 3)
	if v, has := n["timeouts"]; !has || v != nil {
		t.Errorf("timeouts = %v (present %v), want null", v, has)
	}
	if note, _ := n["timeouts_note"].(string); !strings.Contains(note, "niagaraDriver:NiagaraNetwork") || !strings.Contains(note, "not read") {
		t.Errorf("timeouts_note = %q", n["timeouts_note"])
	}
}

func TestStationHealthTimeoutsFailedQueryIsNullWithANoteAndTheOthersStay(t *testing.T) {
	t.Parallel()
	r, _ := toRig(t, toSerialRows, "", toBacnetRows) // no route for the TCP query: the station answers 404
	out := r0(r, Args{"drivers": true})
	n := toNet(t, out, 1)
	if v, has := n["timeouts"]; !has || v != nil {
		t.Errorf("timeouts = %v (present %v), want null", v, has)
	}
	if note, _ := n["timeouts_note"].(string); !strings.Contains(note, "modbusTcp:ModbusTcpNetwork") || !strings.Contains(note, "failed") {
		t.Errorf("timeouts_note = %q", n["timeouts_note"])
	}
	if toComputed(t, toNet(t, out, 0))["one_unanswered_request_s"] != 2.0 {
		t.Errorf("a failed query on one type changed another network: %v", toNet(t, out, 0))
	}
}

func TestStationHealthTimeoutsWarnsAboveTheDefaultRatesAndSaysSo(t *testing.T) {
	t.Parallel()
	r, _ := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	out := r0(r, Args{"drivers": true})
	serial := toTimeouts(t, toNet(t, out, 0))
	ws, _ := serial["warnings"].([]any)
	if len(ws) != 1 || !strings.Contains(ws[0].(string), "2 s") || !strings.Contains(ws[0].(string), "fast rate (1 s)") ||
		!strings.Contains(ws[0].(string), "default") || strings.Contains(ws[0].(string), "normal rate") {
		t.Errorf("serial warnings = %v", ws)
	}
	bacnet := toTimeouts(t, toNet(t, out, 2))
	if w := jsonOf(t, bacnet["warnings"]); !strings.Contains(w, "fast rate (1 s)") || !strings.Contains(w, "normal rate (5 s)") {
		t.Errorf("bacnet warnings = %s", w)
	}
}

func TestStationHealthTimeoutsComparesWithTheRatesOfPollWhenItIsOn(t *testing.T) {
	t.Parallel()
	r, sv := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	routeOrds(sv, boxstation.OrdRoute{Needle: "driver:PollScheduler", Body: []byte(pollHeader +
		"slot:/Drivers/Rs485/pollScheduler,-,-,-,-,-,-,3s,20s,30s,null,-,-,-\n")},
		boxstation.OrdRoute{Needle: "from modbusAsync:ModbusAsyncNetwork", Body: []byte(toSerialRows)},
		boxstation.OrdRoute{Needle: "from modbusTcp:ModbusTcpNetwork", Body: []byte(toTcpRows)},
		boxstation.OrdRoute{Needle: "from bacnet:LocalBacnetDevice", Body: []byte(toBacnetRows)},
		boxstation.OrdRoute{Needle: "bacnet:BacnetPoll", Body: []byte(pollHeader)},
		boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(toNetworksCSV)},
		boxstation.OrdRoute{Needle: "driver:Device", Body: []byte("Slot Path,Name,Type,Bits,Enabled\n")},
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path,Name,Type,Bits,Type\n")})
	out := r0(r, Args{"drivers": true, "poll": true})
	if ws, _ := toTimeouts(t, toNet(t, out, 0))["warnings"].([]any); len(ws) != 0 {
		t.Errorf("2 s against a 3 s fast rate warns: %v", ws)
	}
	// the Tcp network has no scheduler row: it keeps the default rates and says so
	if w := jsonOf(t, toTimeouts(t, toNet(t, out, 1))["warnings"]); !strings.Contains(w, "default") {
		t.Errorf("tcp warnings = %s", w)
	}
}

func TestStationHealthTimeoutsSendsAtMostOneQueryPerNetworkTypeAndOnlyWithDrivers(t *testing.T) {
	t.Parallel()
	r, sv := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	r0(r, Args{"drivers": true})
	count := func(needle string) (n int) {
		for _, o := range ordRequests(sv) {
			if strings.Contains(o, needle) {
				n++
			}
		}
		return n
	}
	for _, needle := range []string{"from modbusAsync:ModbusAsyncNetwork", "from modbusTcp:ModbusTcpNetwork", "from bacnet:LocalBacnetDevice"} {
		if n := count(needle); n != 1 {
			t.Errorf("%s: %d request(s), want 1", needle, n)
		}
	}
	r2, sv2 := toRig(t, toSerialRows, toTcpRows, toBacnetRows)
	r0(r2, Args{})
	for _, o := range ordRequests(sv2) {
		if strings.Contains(o, "ModbusAsyncNetwork") || strings.Contains(o, "LocalBacnetDevice") {
			t.Errorf("a call without drivers read the timeouts: %s", o)
		}
	}
}
