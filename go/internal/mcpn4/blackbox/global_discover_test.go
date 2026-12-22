package blackbox

// n4_global_discover, mode inventory (#1200): every network, device and point of the station with
// status and an address per device, read-only, no traffic on any field network.

import (
	"reflect"
	"strings"
	"testing"
)

func gdCall(r *Rig, args Args) map[string]any { return r.Srv.OK("n4_global_discover", args) }

func TestGlobalDiscoverNetworksCarryTheirDiscoveryClass(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	out := gdCall(r, nil)
	if out["mode"] != "inventory" || out["field_traffic"] != false {
		t.Errorf("mode = %v, field_traffic = %v", out["mode"], out["field_traffic"])
	}
	want := map[string]string{"BacnetNetwork": "available", "NiagaraNetwork": "available", "LonNetwork": "excluded_changes_the_network",
		"NrioNetwork": "excluded_changes_the_network", "ModbusTcpNetwork": "none", "SnmpNetwork": "none", "ObixNetwork": "none", "KnxNetwork": "none"}
	nets := objects(out["networks"])
	if len(nets) != len(want) {
		t.Fatalf("networks = %v", nets)
	}
	for name, class := range want {
		d := gdByName(t, nets, "name", name)["discovery"].(map[string]any)
		if d["class"] != class || d["reason"] == "" {
			t.Errorf("%s: discovery = %v, want class %s with a reason", name, d, class)
		}
	}
	nrio := gdByName(t, nets, "name", "NrioNetwork")
	if nrio["enabled"] != false || !reflect.DeepEqual(nrio["status"], []any{"disabled"}) {
		t.Errorf("NrioNetwork = %v", nrio)
	}
}

func TestGlobalDiscoverDevicesCarryTheirDriversAddressFields(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	devs := objects(gdCall(r, nil)["devices"])
	for name, want := range map[string]map[string]any{
		"Ahu1":   {"address": "2:0c", "instance": "device:2012"},
		"Meter":  {"deviceAddress": "7", "ipAddress": "10.0.0.7", "port": "502"},
		"Sup":    {"address": "ip:10.0.0.9", "hostModel": "Jace8000", "version": "4.14.0.162"},
		"Switch": {"ipAddress": "10.0.0.20", "port": "161"},
		"Hub":    {"lobby": "http://10.0.0.30/obix"},
	} {
		d := gdByName(t, devs, "name", name)
		if !reflect.DeepEqual(d["address"], want) || d["address_note"] != nil {
			t.Errorf("%s: address = %v, note = %v", name, d["address"], d["address_note"])
		}
	}
	meter := gdByName(t, devs, "name", "Meter")
	if meter["network"] != "slot:/Drivers/ModbusTcpNetwork" || meter["fault_cause"] != nil || meter["last_ok"] != "2026-12-13 10:00" ||
		meter["last_fail_cause"] != "timeout" || !reflect.DeepEqual(meter["status"], []any{"down"}) || meter["point_count"] != 1.0 {
		t.Errorf("Meter = %v", meter)
	}
}

func TestGlobalDiscoverTypeWithoutAKnownAddressIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	k := gdByName(t, objects(gdCall(r, nil)["devices"]), "name", "K1")
	note, _ := k["address_note"].(string)
	if k["address"] != nil || !strings.Contains(note, "knx:KnxDevice") {
		t.Errorf("K1: address = %v, note = %q", k["address"], note)
	}
}

func TestGlobalDiscoverFailedAddressQueryLeavesTheRestIntact(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t, "from niagaraDriver:NiagaraStation")
	out := gdCall(r, nil)
	sup := gdByName(t, objects(out["devices"]), "name", "Sup")
	note, _ := sup["address_note"].(string)
	if sup["address"] != nil || !strings.Contains(note, "failed") {
		t.Errorf("Sup: address = %v, note = %q", sup["address"], note)
	}
	if ahu := gdByName(t, objects(out["devices"]), "name", "Ahu1"); ahu["address"] == nil || len(objects(out["networks"])) != 8 {
		t.Errorf("Ahu1 = %v, networks = %d", ahu, len(objects(out["networks"])))
	}
}

func TestGlobalDiscoverLocalDeviceIsFlaggedAndLeftOutOfTheTotals(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	out := gdCall(r, nil)
	local := gdByName(t, objects(out["devices"]), "name", "localDevice")
	if local["local_device"] != true {
		t.Errorf("localDevice = %v", local)
	}
	totals := out["totals"].(map[string]any)
	if totals["networks"] != 8.0 || totals["devices"] != 6.0 || totals["points"] != 4.0 || totals["truncated"] != false {
		t.Errorf("totals = %v", totals)
	}
	if bac := gdByName(t, objects(out["networks"]), "name", "BacnetNetwork"); bac["devices"] != 1.0 || bac["points"] != 3.0 {
		t.Errorf("BacnetNetwork = %v", bac)
	}
}

func TestGlobalDiscoverPointsPerDeviceByFlagWithACap(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	pts := objects(gdCall(r, Args{"max_not_ok": 1})["points"])
	p := gdByName(t, pts, "device", "slot:/Drivers/BacnetNetwork/Ahu1")
	if p["total"] != 3.0 || !reflect.DeepEqual(p["by_flag"], map[string]any{"down": 1.0, "stale": 2.0}) || p["not_ok_count"] != 2.0 ||
		len(objects(p["not_ok"])) != 1 || p["not_ok_truncated"] != true {
		t.Errorf("Ahu1 points = %v", p)
	}
}

func TestGlobalDiscoverCutQueryMakesTheTotalsLowerBounds(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	out := gdCall(r, Args{"max_rows": 2})
	totals := out["totals"].(map[string]any)
	if out["truncated"] != true || totals["truncated"] != true || out["totals_note"] == nil {
		t.Errorf("truncated = %v, totals = %v", out["truncated"], totals)
	}
}

func TestGlobalDiscoverCoverageSaysWhatTheInventoryCannotShow(t *testing.T) {
	t.Parallel()
	r, _ := gdRig(t)
	cov := objects(gdCall(r, nil)["coverage"])
	if len(cov) != 8 {
		t.Fatalf("coverage = %v", cov)
	}
	bac := gdByName(t, cov, "type", "bacnet:BacnetNetwork")
	if txt, _ := bac["text"].(string); !strings.Contains(txt, "not shown") {
		t.Errorf("bacnet coverage = %v", bac)
	}
	if txt, _ := gdByName(t, cov, "type", "modbusTcp:ModbusTcpNetwork")["text"].(string); !strings.Contains(txt, "not discoverable, inventory only") {
		t.Errorf("modbus coverage = %q", txt)
	}
}

func TestGlobalDiscoverReadsOnlyAndRefusesAnUnavailableMode(t *testing.T) {
	t.Parallel()
	r, sv := gdRig(t)
	gdCall(r, nil)
	for _, q := range ordRequests(sv) {
		if strings.Contains(q, "invoke") {
			t.Errorf("request %q is not a read", q)
		}
	}
	if msg := r.Srv.Err("n4_global_discover", Args{"mode": "discover"}); !strings.Contains(msg, "n4_global_discover_run") {
		t.Errorf("mode discover: %q", msg)
	}
}
