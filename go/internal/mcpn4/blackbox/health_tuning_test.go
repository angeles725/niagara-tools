package blackbox

// n4_station_health drivers=true tuning=true: the tuning policies of each driver network and
// the findings on them (#1188). The points query carries the proxy's tuningPolicyName as a sixth
// column, so the count of proxy points per policy costs no request.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	tuneHeader = "Slot Path,Stale Time,Min Write Time,Max Write Time,Write On Start,Write On Up,Write On Enabled\n"
	// Modbus holds one policy at defaults; Bacnet two policies, each with points on it.
	tunePoliciesCSV = tuneHeader +
		"slot:/Drivers/ModbusNetwork/TuningPolicies/defaultPolicy,0s,0s,0s,true,true,true\n" +
		"slot:/Drivers/BacnetNetwork/TuningPolicies/fast,1m,10s,0s,false,true,true\n" +
		"slot:/Drivers/BacnetNetwork/TuningPolicies/slow,5m,0s,1h,true,true,true\n"
	tunePointsCSV = "Slot Path,Name,Type,Bits,Type,Policy\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1/points/Temp,Temp,control:NumericPoint,20,bacnet:BacnetNumericProxyExt,fast\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1/points/Fan,Fan,control:BooleanPoint,0,bacnet:BacnetBooleanProxyExt,slow\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1/points/Oat,Oat,control:NumericPoint,0,bacnet:BacnetNumericProxyExt,slow\n" +
		"slot:/Drivers/ModbusNetwork/Meter1/points/kW,kW,control:NumericPoint,2,modbusAsync:ModbusClientNumericProxyExt,defaultPolicy\n" +
		"slot:/Drivers/ModbusNetwork/Meter1/points/kWh,kWh,control:NumericPoint,0,modbusAsync:ModbusClientNumericProxyExt,defaultPolicy\n" +
		"slot:/Drivers/ModbusNetwork/Meter1/points/Calc,Calc,control:NumericWritable,2,control:NullProxyExt,\n" +
		"slot:/Logic/Setpoint,Setpoint,control:NumericWritable,2,control:NullProxyExt,\n"
)

func tuneRig(t *testing.T, policies string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxHealthRig(t)
	routeOrds(sv, boxstation.OrdRoute{Needle: "driver:TuningPolicy", Body: []byte(policies)},
		boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(drvNetworksCSV)},
		boxstation.OrdRoute{Needle: "driver:Device", Body: []byte(drvDevicesCSV)},
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte(tunePointsCSV)})
	return r, sv
}

func tuneNets(t *testing.T, r *Rig) []map[string]any {
	t.Helper()
	return objects(shxSection(t, r0(r, Args{"drivers": true, "tuning": true}), "drivers")["networks"])
}

func TestStationHealthTuningGivesThreeFindingsForOneDefaultPolicy(t *testing.T) {
	t.Parallel()
	r, _ := tuneRig(t, tunePoliciesCSV)
	tuning := tuneNets(t, r)[1]["tuning"].(map[string]any)
	want := []any{"only the default policy", "stale time 0", "write on start on every policy"}
	if !reflect.DeepEqual(tuning["findings"], want) {
		t.Errorf("findings = %v", tuning["findings"])
	}
	policy := map[string]any{"policy": "slot:/Drivers/ModbusNetwork/TuningPolicies/defaultPolicy", "name": "defaultPolicy",
		"stale_time": "0s", "min_write_time": "0s", "max_write_time": "0s", "write_on_start": true,
		"write_on_up": true, "write_on_enabled": true, "points": 2.0}
	if got := tuning["policies"]; !reflect.DeepEqual(got, []any{policy}) || tuning["points_unmatched"] != 0.0 {
		t.Errorf("policies = %v, unmatched %v", got, tuning["points_unmatched"])
	}
}

func TestStationHealthTuningGivesNoFindingForTwoPoliciesWithPointsOnEach(t *testing.T) {
	t.Parallel()
	r, _ := tuneRig(t, tunePoliciesCSV)
	tuning := tuneNets(t, r)[0]["tuning"].(map[string]any)
	if len(tuning["findings"].([]any)) != 0 {
		t.Errorf("findings = %v", tuning["findings"])
	}
	counts := map[string]any{}
	for _, p := range objects(tuning["policies"]) {
		counts[p["name"].(string)] = p["points"]
	}
	if !reflect.DeepEqual(counts, map[string]any{"fast": 1.0, "slow": 2.0}) {
		t.Errorf("points per policy = %v", counts)
	}
}

// A policy the station gave no value for is null, never a default: no finding rests on it.
func TestStationHealthTuningLeavesAnUnansweredColumnNullAndRaisesNoFindingOnIt(t *testing.T) {
	t.Parallel()
	r, _ := tuneRig(t, tuneHeader+"slot:/Drivers/ModbusNetwork/TuningPolicies/defaultPolicy,null,0s,0s,,true,true\n")
	tuning := tuneNets(t, r)[1]["tuning"].(map[string]any)
	p := objects(tuning["policies"])[0]
	if p["stale_time"] != nil || p["write_on_start"] != nil || p["min_write_time"] != "0s" {
		t.Errorf("policy = %v", p)
	}
	if f := tuning["findings"].([]any); len(f) != 0 {
		t.Errorf("a finding rests on an unanswered value: %v", f)
	}
}

func TestStationHealthTuningCountsPointsOfAnUnknownPolicy(t *testing.T) {
	t.Parallel()
	r, _ := tuneRig(t, tuneHeader+"slot:/Drivers/BacnetNetwork/TuningPolicies/fast,1m,0s,0s,false,true,true\n")
	tuning := tuneNets(t, r)[0]["tuning"].(map[string]any)
	if tuning["points_unmatched"] != 2.0 || objects(tuning["policies"])[0]["points"] != 1.0 {
		t.Errorf("tuning = %v", tuning)
	}
}

func TestStationHealthTuningIsNullWithANoteWhenTheSelectFailsAndTheRestIsUnchanged(t *testing.T) {
	t.Parallel()
	r, _ := tuneRig(t, "")
	base, _ := tuneRig(t, "")
	want := r0(base, Args{"drivers": true})["drivers"].(map[string]any)
	got := shxSection(t, r0(r, Args{"drivers": true, "tuning": true}), "drivers")
	for i, n := range objects(got["networks"]) {
		if note, _ := n["tuning_note"].(string); n["tuning"] != nil || !strings.Contains(note, "driver:TuningPolicy") {
			t.Errorf("network %d: tuning %v, note %q", i, n["tuning"], note)
		}
		delete(n, "tuning")
		delete(n, "tuning_note")
		if !reflect.DeepEqual(n, objects(want["networks"])[i]) {
			t.Errorf("network %d changed: %v", i, n)
		}
	}
	if !reflect.DeepEqual(got["totals"], want["totals"]) {
		t.Errorf("totals = %v", got["totals"])
	}
}

// tuning=true adds the policy select only: the proxy policy name rides in the points query.
func TestStationHealthTuningSendsOneMoreRequestAndIsOffByDefault(t *testing.T) {
	t.Parallel()
	r, sv := tuneRig(t, tunePoliciesCSV)
	r0(r, Args{"drivers": true})
	plain := ordRequests(sv)
	for _, req := range plain {
		if strings.Contains(req, "tuningPolicyName") || strings.Contains(req, "TuningPolicy") {
			t.Errorf("tuning query without tuning=true: %s", req)
		}
	}
	r, sv = tuneRig(t, tunePoliciesCSV)
	r0(r, Args{"drivers": true, "tuning": true})
	if got := ordRequests(sv); len(got) != len(plain)+1 {
		t.Errorf("requests = %d, want %d", len(got), len(plain)+1)
	}
	if text := r.Srv.Err("n4_station_health", Args{"tuning": true}); !strings.Contains(text, "tuning=true needs drivers=true") {
		t.Errorf("error = %q", text)
	}
}
