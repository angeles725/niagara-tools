package blackbox

// n4_mstp_report (#1282): per MS/TP port its address, Max Master, baud and devices, with the
// findings the settings alone can prove. Read-only.

import (
	"reflect"
	"strings"
	"testing"
)

func TestMstpReportGivesEachPortItsSettingsAndDevices(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "MstpPort1", netNum: 2, addr: 1, maxMstr: 60}},
		[]mstpDev{{"Ahu1", "2:0c"}, {"Ahu2", "2:0d"}})
	out := r.Srv.OK("n4_mstp_report", nil)
	p := mstpPortOf(t, out, "MstpPort1")
	for k, want := range map[string]any{"mstp_address": 1.0, "max_master": 60.0, "max_info_frames": 20.0, "baud": "baud_76800",
		"baud_bps": 76800.0, "port_name": "COM1", "trunk": 1.0, "network_number": 2.0, "usage_timeout": "ms_20", "tx_throttle": 10.0} {
		if p[k] != want {
			t.Errorf("%s = %v, want %v", k, p[k], want)
		}
	}
	devs := objects(p["devices"])
	if len(devs) != 2 || devs[0]["name"] != "Ahu1" || devs[0]["mac"] != 12.0 || devs[1]["mac"] != 13.0 {
		t.Errorf("devices = %v (the local device is not one of them)", devs)
	}
	if len(objects(out["findings"])) != 0 || !strings.Contains(out["note"].(string), "reads configuration, not the wire") {
		t.Errorf("findings = %v, note = %v", out["findings"], out["note"])
	}
}

func TestMstpReportStationMacAboveItsOwnMaxMasterIsAnError(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "MstpPort1", netNum: 2, addr: 5, maxMstr: 3}}, nil)
	got := mstpFindings(r.Srv.OK("n4_mstp_report", nil), "station_mac_above_max_master")
	if len(got) != 1 || got[0]["severity"] != "error" || got[0]["port"] != "MstpPort1" {
		t.Fatalf("findings = %v", got)
	}
	gdrContains(t, "text", got[0]["text"], "Nothing in the station's code stops it", "contradictory")
}

func TestMstpReportDeviceAboveMaxMasterIsOnlyInformation(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "MstpPort1", netNum: 2, addr: 1, maxMstr: 60}}, []mstpDev{{"Far", "2:5b"}})
	out := r.Srv.OK("n4_mstp_report", nil)
	got := objects(out["findings"])
	if len(got) != 1 || got[0]["finding"] != "device_mac_above_station_max_master" || got[0]["severity"] != "info" {
		t.Fatalf("findings = %v", got)
	}
	gdrContains(t, "text", got[0]["text"], "depends on the node that polls that MAC", "highest-MAC master")
	if !reflect.DeepEqual(got[0]["devices"], []any{map[string]any{"device": mstpBase + "/Far", "mac": 91.0}}) {
		t.Errorf("devices = %v", got[0]["devices"])
	}
}

func TestMstpReportDuplicateMacOnOnePortButNotOnTwo(t *testing.T) {
	t.Parallel()
	devs := []mstpDev{{"A", "2:0c"}, {"B", "2:0c"}}
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 127}}, devs)
	got := mstpFindings(r.Srv.OK("n4_mstp_report", nil), "duplicate_mac")
	if len(got) != 1 || got[0]["mac"] != 12.0 || len(got[0]["devices"].([]any)) != 2 {
		t.Errorf("one port: duplicate_mac = %v", got)
	}
	r2, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 127}, {name: "P2", netNum: 3, addr: 1, maxMstr: 127}},
		[]mstpDev{{"A", "2:0c"}, {"B", "3:0c"}})
	out := r2.Srv.OK("n4_mstp_report", nil)
	if got := mstpFindings(out, "duplicate_mac"); len(got) != 0 {
		t.Errorf("two ports: duplicate_mac = %v", got)
	}
}

func TestMstpReportDeviceWithNoPortIsUnassignedWithNoFinding(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 10}}, []mstpDev{{"A", "9:5b"}, {"Ip", "2:c0 a8 01 0a ba c0"}})
	out := r.Srv.OK("n4_mstp_report", nil)
	net := objects(out["networks"])[0]
	un := objects(net["unassigned"])
	if len(un) != 1 || un[0]["name"] != "A" || len(objects(out["findings"])) != 0 || net["devices_not_mstp"] != 1.0 {
		t.Errorf("unassigned = %v, findings = %v, not mstp = %v", un, out["findings"], net["devices_not_mstp"])
	}
}

func TestMstpReportNetworkWithNoMstpPortIsAnEmptyListNotAnError(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, nil, []mstpDev{{"A", "2:0c"}})
	out := r.Srv.OK("n4_mstp_report", nil)
	net := objects(out["networks"])[0]
	if ports, ok := net["ports"].([]any); !ok || len(ports) != 0 || out["ports_total"] != 0.0 {
		t.Errorf("ports = %v, total = %v", net["ports"], out["ports_total"])
	}
}

func TestMstpReportSlotTheStationDoesNotAnswerIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60, omit: []string{"usageTimeout", "txThrottle"}}}, nil)
	p := mstpPortOf(t, r.Srv.OK("n4_mstp_report", nil), "P1")
	if p["usage_timeout"] != nil || p["tx_throttle"] != nil {
		t.Errorf("hidden slots = %v, %v", p["usage_timeout"], p["tx_throttle"])
	}
	notes := strings.Join(strs(p["notes"]), " ")
	gdrContains(t, "notes", notes, "usageTimeout", "txThrottle")
}

func TestMstpReportMoreThanSixPortsIsAFinding(t *testing.T) {
	t.Parallel()
	var ports []mstpPort
	for i := 1; i <= 7; i++ {
		ports = append(ports, mstpPort{name: "P" + string(rune('0'+i)), netNum: i, addr: 1, maxMstr: 127})
	}
	r, _ := mstpRig(t, ports, nil)
	out := r.Srv.OK("n4_mstp_report", nil)
	if got := mstpFindings(out, "mstp_ports_over_6"); len(got) != 1 || out["ports_total"] != 7.0 {
		t.Errorf("findings = %v, total = %v", got, out["ports_total"])
	}
}
