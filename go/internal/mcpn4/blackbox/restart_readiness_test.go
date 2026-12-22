package blackbox

// n4_restart_readiness (#1227): what each writable proxy point would send to the field after a station restart,
// from the three write flags of its tuning policy, the saved health of its device, its Fallback and its saved inputs,
// and the driver. A verdict from a closed list (start-write, up-write-after-ping, no-write-until-change, nothing-null,
// nrio-zero-image), always "from configuration and code reading, not measured". Read-only, one BQL per table.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	rdyDrivers = "slot:/Drivers/"
	rdyPoints  = "Slot Path,Type,Proxy Type,Policy,Fallback,In1,In8,Expiry\n"
	rdyNull    = "- {null}"
	rdyOK      = "1.0 {ok}"
)

// rdyPoint is one row of the points table: net/device/point path, writable type, driver proxy type, policy name,
// fallback, in1, in8 and overrideExpiration, as the station prints them.
func rdyPoint(path, typ, proxy, policy, fallback, in1, in8 string) string {
	return rdyDrivers + path + "," + typ + "," + proxy + "," + policy + "," + fallback + "," + in1 + "," + in8 + ",null\n"
}

const rdyW = "control:NumericWritable"

// rdyTables answers each table of the report; a table set to "" is not answered (the station refuses it).
type rdyTables struct{ points, policies, devices, networks, nrio string }

func rdyFull() rdyTables {
	return rdyTables{
		points: rdyPoints +
			rdyPoint("ModbusNet/DevM/points/MStart", rdyW, "modbusAsync:ModbusAsyncNumericProxyExt", "defaultPolicy", rdyOK, rdyNull, rdyNull) +
			rdyPoint("ModbusNet/DevM/points/MNull", rdyW, "modbusAsync:ModbusAsyncNumericProxyExt", "defaultPolicy", rdyNull, rdyNull, rdyNull) +
			rdyPoint("BacnetNet/DevUp/points/BUp", rdyW, "bacnet:BacnetNumericProxyExt", "defaultPolicy", rdyOK, rdyNull, rdyNull) +
			rdyPoint("BacnetNet/DevDown/points/BDown", rdyW, "bacnet:BacnetNumericProxyExt", "defaultPolicy", rdyOK, "5.0 {ok}", rdyNull) +
			rdyPoint("BacnetNet/DevUp/points/BQuiet", rdyW, "bacnet:BacnetNumericProxyExt", "quiet", rdyOK, rdyNull, rdyNull) +
			rdyPoint("NiagaraNet/DevN/points/NPt", rdyW, "niagaraDriver:NiagaraNumericProxyExt", "defaultPolicy", rdyOK, rdyNull, rdyNull) +
			rdyPoint("NrioNet/DevR/points/RNull", rdyW, "nrio:Nrio16WriteProxyExt", "defaultPolicy", rdyNull, rdyNull, rdyNull) +
			rdyPoint("LonNet/DevL/points/LPt", rdyW, "lonworks:LonNumericProxyExt", "defaultPolicy", rdyOK, rdyNull, rdyNull) +
			rdyPoint("ModbusNet/DevM/points/Plain", "control:NumericPoint", "modbusAsync:ModbusAsyncNumericProxyExt", "defaultPolicy", "", "", "") +
			rdyPoint("ModbusNet/DevM/points/NoProxy", rdyW, "control:NullProxyExt", "", rdyOK, rdyNull, rdyNull),
		policies: "Slot Path,Stale,MinWrite,MaxWrite,OnStart,OnUp,OnEnabled\n" +
			rdyDrivers + "ModbusNet/TuningPolicies/defaultPolicy,0,0,0,true,true,true\n" +
			rdyDrivers + "BacnetNet/TuningPolicies/defaultPolicy,0,0,0,true,true,true\n" + rdyDrivers + "BacnetNet/TuningPolicies/quiet,0,0,0,false,true,true\n" +
			rdyDrivers + "NiagaraNet/TuningPolicies/defaultPolicy,0,0,0,true,true,true\n" + rdyDrivers + "NrioNet/TuningPolicies/defaultPolicy,0,0,0,false,true,true\n" +
			rdyDrivers + "LonNet/TuningPolicies/defaultPolicy,0,0,0,true,true,true\n",
		devices: "Slot Path,Down\n" + rdyDrivers + "ModbusNet/DevM,false\n" + rdyDrivers + "BacnetNet/DevUp,false\n" + rdyDrivers + "BacnetNet/DevDown,true\n" +
			rdyDrivers + "NiagaraNet/DevN,false\n" + rdyDrivers + "NrioNet/DevR,false\n" + rdyDrivers + "LonNet/DevL,false\n",
		networks: "Slot Path,Type\n" + rdyDrivers + "ModbusNet,modbusAsync:ModbusAsyncNetwork\n" + rdyDrivers + "BacnetNet,bacnet:BacnetNetwork\n" +
			rdyDrivers + "NiagaraNet,niagaraDriver:NiagaraNetwork\n" + rdyDrivers + "NrioNet,nrio:NrioNetwork\n" + rdyDrivers + "LonNet,lonworks:LonNetwork\n",
		nrio: "Slot Path,Comm Loss\n" + rdyDrivers + "NrioNet/Mod1,false\n" + rdyDrivers + "NrioNet/Mod2,true\n",
	}
}

func rdyRig(t *testing.T, tb rdyTables) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	var routes []boxstation.OrdRoute
	for _, e := range []struct{ needle, body string }{{"from driver:DeviceNetwork", tb.networks}, {"from driver:Device", tb.devices},
		{"from driver:TuningPolicy", tb.policies}, {"from control:ControlPoint", tb.points}, {"from nrio:NrioModule", tb.nrio}} {
		if e.body != "" {
			routes = append(routes, boxstation.OrdRoute{Needle: e.needle, Body: []byte(e.body)})
		}
	}
	routeOrds(sv, routes...)
	return r, sv
}

func rdyRun(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_restart_readiness", args)
}

// rdyVerdicts is the verdict of each point by last path segment ("" for no verdict).
func rdyVerdicts(out map[string]any) map[string]string {
	got := map[string]string{}
	for _, it := range objects(out["points"].(map[string]any)["items"]) {
		ord := it["ord"].(string)
		v, _ := it["verdict"].(string)
		got[ord[strings.LastIndex(ord, "/")+1:]] = v
	}
	return got
}

func TestRestartReadinessGivesOneVerdictFromTheClosedListForEachDriverAndPointState(t *testing.T) {
	t.Parallel()
	r, _ := rdyRig(t, rdyFull())
	out := rdyRun(r, nil)
	want := map[string]string{"MStart": "start-write", "MNull": "nothing-null", "BUp": "start-write", "BDown": "up-write-after-ping",
		"BQuiet": "no-write-until-change", "NPt": "no-write-until-change", "RNull": "nrio-zero-image", "LPt": ""}
	got := rdyVerdicts(out)
	for name, verdict := range want {
		if got[name] != verdict {
			t.Errorf("%s = %q, want %q", name, got[name], verdict)
		}
	}
	if _, listed := got["Plain"]; listed || len(got) != len(want) {
		t.Errorf("points listed = %v: a point that is not a writable proxy is no row", got)
	}
}

func TestRestartReadinessEveryVerdictTextSaysItIsNotMeasuredAndTheDriverNotCoveredIsSaid(t *testing.T) {
	t.Parallel()
	r, _ := rdyRig(t, rdyFull())
	for _, it := range objects(rdyRun(r, nil)["points"].(map[string]any)["items"]) {
		text, _ := it["text"].(string)
		if it["verdict"] != nil && !strings.Contains(text, "from configuration and code reading, not measured") {
			t.Errorf("%v: text %q", it["ord"], text)
		}
		if strings.HasSuffix(it["ord"].(string), "/LPt") && it["note"] != "driver not covered" {
			t.Errorf("LPt = %v", it)
		}
	}
}

func TestRestartReadinessShowsTheFlagsThePolicyTheDeviceAndTheSavedInputsOfAPoint(t *testing.T) {
	t.Parallel()
	r, _ := rdyRig(t, rdyFull())
	var down map[string]any
	for _, it := range objects(rdyRun(r, nil)["points"].(map[string]any)["items"]) {
		if strings.HasSuffix(it["ord"].(string), "/BDown") {
			down = it
		}
	}
	if down["driver"] != "bacnet" || down["policy"] != "defaultPolicy" || down["write_on_start"] != true || down["write_on_up"] != true ||
		down["write_on_enabled"] != true || down["device_down"] != true || down["fallback_null"] != false || down["in1"] != "5.0 {ok}" ||
		down["in8"] != nil || down["max_write_time"] != "0" {
		t.Errorf("BDown = %v", down)
	}
}

func TestRestartReadinessTotalsPerNetworkAndPerVerdict(t *testing.T) {
	t.Parallel()
	r, _ := rdyRig(t, rdyFull())
	out := rdyRun(r, nil)
	by := out["totals"].(map[string]any)["by_verdict"].(map[string]any)
	if by["start-write"] != 2.0 || by["nothing-null"] != 1.0 || by["no-write-until-change"] != 2.0 || by["not_covered"] != 1.0 {
		t.Errorf("by_verdict = %v", by)
	}
	net := out["totals"].(map[string]any)["by_network"].(map[string]any)["station:|slot:/Drivers/BacnetNet"].(map[string]any)
	if net["total"] != 3.0 || net["verdicts"].(map[string]any)["up-write-after-ping"] != 1.0 {
		t.Errorf("BacnetNet = %v", net)
	}
}
