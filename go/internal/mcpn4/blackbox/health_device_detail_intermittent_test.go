package blackbox

// n4_station_health drivers=true device_detail=true: the device that is neither down nor in fault
// but has proxy points in fault (#1226). It answers some requests and times out on others: a good
// answer resets the failure counter, so the station never marks it down. The list is built from
// the rows the section already reads: no request is added, and it is a lead from status only.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// Bits: 2 fault, 4 down, 1 disabled. Network A holds one intermittent device (DevA, 3 of 4 points in
// fault) among a device with all points ok (DevB), a disabled one (DevC), one in fault (DevD) and
// one down (DevE), the last three with points in fault that must not list them. Network B holds a
// down device (X) and an intermittent one (Y). Network C has nothing wrong.
const (
	imNetworksCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/A,A,modbusAsync:ModbusAsyncNetwork,0,true\n" +
		"slot:/Drivers/B,B,modbusTcp:ModbusTcpNetwork,0,true\n" +
		"slot:/Drivers/C,C,bacnet:BacnetNetwork,0,true\n"
	imDevicesCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/A/DevA,DevA,modbusAsync:ModbusAsyncDevice,0,true\n" +
		"slot:/Drivers/A/DevB,DevB,modbusAsync:ModbusAsyncDevice,0,true\n" +
		"slot:/Drivers/A/DevC,DevC,modbusAsync:ModbusAsyncDevice,1,false\n" +
		"slot:/Drivers/A/DevD,DevD,modbusAsync:ModbusAsyncDevice,2,true\n" +
		"slot:/Drivers/A/DevE,DevE,modbusAsync:ModbusAsyncDevice,4,true\n" +
		"slot:/Drivers/B/X,X,modbusTcp:ModbusTcpDevice,4,true\n" +
		"slot:/Drivers/B/Y,Y,modbusTcp:ModbusTcpDevice,0,true\n" +
		"slot:/Drivers/B/Z,Z,modbusTcp:ModbusTcpDevice,0,true\n" +
		"slot:/Drivers/C/Ahu1,Ahu1,bacnet:BacnetDevice,0,true\n"
)

var imPointsCSV = "Slot Path,Name,Type,Bits,Type\n" +
	imPoints("A/DevA", 2, 2, 2, 0) + imPoints("A/DevB", 0, 0) + imPoints("A/DevC", 2, 2) + imPoints("A/DevD", 2) +
	imPoints("A/DevE", 2, 2) + imPoints("B/X", 2) + imPoints("B/Y", 2, 0) + imPoints("B/Z", 0) + imPoints("C/Ahu1", 0, 16)

// imPoints is one proxy point per bits value under slot:/Drivers/<device>/points, one row each.
func imPoints(device string, bits ...int) string {
	var b strings.Builder
	for i, n := range bits {
		name := "p" + string(rune('a'+i))
		b.WriteString("slot:/Drivers/" + device + "/points/" + name + "," + name + ",control:NumericPoint," +
			string(rune('0'+n/10)) + string(rune('0'+n%10)) + ",modbusAsync:ModbusClientNumericProxyExt\n")
	}
	return b.String()
}

func imRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxHealthRig(t)
	routeOrds(sv, boxstation.OrdRoute{Needle: "health.lastFailCause", Body: []byte("Slot Path,Type,Fault Cause,Last Ok Time,Last Fail Time,Last Fail Cause,Device Address,Address\n")},
		boxstation.OrdRoute{Needle: "serialPortConfig", Body: []byte("Slot Path,Port Name\n")},
		boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(imNetworksCSV)},
		boxstation.OrdRoute{Needle: "driver:Device", Body: []byte(imDevicesCSV)},
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte(imPointsCSV)})
	return r, sv
}

func imNetwork(t *testing.T, out map[string]any, i int) map[string]any {
	t.Helper()
	return objects(shxSection(t, out, "drivers")["networks"])[i]
}

func TestStationHealthDeviceDetailNamesTheIntermittentDevice(t *testing.T) {
	t.Parallel()
	r, _ := imRig(t)
	a := imNetwork(t, r0(r, Args{"drivers": true, "device_detail": true}), 0)
	want := []any{map[string]any{"device": "slot:/Drivers/A/DevA", "fault_points": 3.0, "total_points": 4.0}}
	if !reflect.DeepEqual(a["intermittent"], want) {
		t.Errorf("intermittent = %v, want %v (a device with its points ok, disabled, in fault or down is not listed)", a["intermittent"], want)
	}
	p, _ := a["pattern"].(map[string]any)
	hint, _ := p["hint"].(string)
	if p["kind"] != "intermittent" || p["devices"] != 1.0 || p["total"] != 5.0 ||
		!strings.Contains(hint, "points in fault") || !strings.Contains(hint, "check wiring, address and gateway") ||
		!strings.Contains(hint, "each timeout slows the whole trunk") {
		t.Errorf("pattern = %v", a["pattern"])
	}
	if note, _ := a["intermittent_note"].(string); !strings.Contains(note, "status only") || !strings.Contains(note, "cause of a point's fault was not read") {
		t.Errorf("intermittent_note = %q", a["intermittent_note"])
	}
}

func TestStationHealthDeviceDetailKeepsTheDownPatternAndStillListsTheIntermittentDevice(t *testing.T) {
	t.Parallel()
	r, _ := imRig(t)
	b := imNetwork(t, r0(r, Args{"drivers": true, "device_detail": true}), 1)
	want := []any{map[string]any{"device": "slot:/Drivers/B/Y", "fault_points": 1.0, "total_points": 2.0}}
	if !reflect.DeepEqual(b["intermittent"], want) {
		t.Errorf("intermittent = %v, want %v (the down device X is not listed)", b["intermittent"], want)
	}
	if p, _ := b["pattern"].(map[string]any); p["kind"] != "single" || p["down"] != 1.0 || p["total"] != 3.0 {
		t.Errorf("pattern = %v, want the single-device pattern of the down device", b["pattern"])
	}
}

func TestStationHealthDeviceDetailHasNoIntermittentDeviceWhereNoneIs(t *testing.T) {
	t.Parallel()
	r, _ := imRig(t)
	c := imNetwork(t, r0(r, Args{"drivers": true, "device_detail": true}), 2)
	if got, ok := c["intermittent"].([]any); !ok || len(got) != 0 {
		t.Errorf("intermittent = %v, want []", c["intermittent"])
	}
	if _, has := c["intermittent_note"]; has || c["pattern"] != nil {
		t.Errorf("pattern %v, intermittent_note %v", c["pattern"], c["intermittent_note"])
	}
}

// The list joins rows already read: device_detail sends the same five requests as before (the three
// health queries and the two detail queries), beside the timeout selects of drivers=true (#1216).
func TestStationHealthIntermittentListSendsNoRequestOfItsOwn(t *testing.T) {
	t.Parallel()
	r, sv := imRig(t)
	r0(r, Args{"drivers": true, "device_detail": true})
	n := 0
	for _, o := range ordRequests(sv) {
		if !strings.Contains(o, "retryCount") && !strings.Contains(o, "apduTimeout") {
			n++
		}
	}
	if n != 5 {
		t.Errorf("%d ORD requests besides the timeout selects, want the 3 health and 2 detail queries: %q", n, ordRequests(sv))
	}
}

func TestStationHealthDriversWithoutDeviceDetailHasNoIntermittentList(t *testing.T) {
	t.Parallel()
	r, _ := imRig(t)
	for i := 0; i < 3; i++ {
		n := imNetwork(t, r0(r, Args{"drivers": true}), i)
		if _, has := n["intermittent"]; has {
			t.Errorf("network %d has intermittent without device_detail: %v", i, n)
		}
	}
}
