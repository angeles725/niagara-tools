package blackbox

// n4_override_audit device_level (#1228): the BACnet device's own active level (the priorityArray
// facet, "bac=N") beside the station's. The facet's printed form comes from the platform code, not
// from a station: the fixtures hold the form the code gives.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const oaDevHeader = "Slot Path,Out,Override Expiration,Facets\n"

func oaDeviceRig(t *testing.T, rows string) *Rig {
	t.Helper()
	r, _, _ := oaRig(t, oaDevHeader+rows, oaNoRows)
	return r
}

func mismatches(out map[string]any) map[string]map[string]any {
	by := map[string]map[string]any{}
	for _, m := range objects(out["device_level_mismatches"]) {
		by[m["writable"].(string)] = m
	}
	return by
}

func TestOverrideAuditShowsTheDeviceLevelBesideTheStationsAndFlagsAHigherOne(t *testing.T) {
	t.Parallel()
	r := oaDeviceRig(t,
		"slot:/Folder/Fan,75.0 {ok} @ 8,null,units=u:percent|priorityArray=s:bac=8\n"+
			"slot:/Folder/Pump,1.0 {ok} @ 8,null,priorityArray=s:bac=1\n"+
			"slot:/Folder/Valve,20.0 {ok} @ 16,null,priorityArray=s:bac=8\n"+
			"slot:/Folder/Auto,5.0 {ok} @ def,null,priorityArray=s:bac=10\n")
	out := r.Srv.OK("n4_override_audit", Args{})
	if fan := oaEntry(t, out, "Fan"); fan["device_level"] != 8.0 || fan["level_mismatch"] != false {
		t.Errorf("Fan (station 8, device 8) = %v", fan)
	}
	if pump := oaEntry(t, out, "Pump"); pump["device_level"] != 1.0 || pump["level_mismatch"] != true {
		t.Errorf("Pump (station 8, device 1) = %v", pump)
	}
	got := mismatches(out)
	if len(got) != 3 || got["station:|slot:/Folder/Fan"] != nil {
		t.Fatalf("device_level_mismatches = %v", out["device_level_mismatches"])
	}
	// a writable at its base level is no override, yet the device may still obey a higher one
	valve := got["station:|slot:/Folder/Valve"]
	if valve["station_level"] != "16" || valve["device_level"] != 8.0 || valve["overridden"] != false {
		t.Errorf("Valve (station 16, device 8) = %v", valve)
	}
	if auto := got["station:|slot:/Folder/Auto"]; auto["station_level"] != "def" || auto["device_level"] != 10.0 {
		t.Errorf("Auto (station def, device 10) = %v", auto)
	}
	if pump := got["station:|slot:/Folder/Pump"]; pump["overridden"] != true {
		t.Errorf("Pump = %v", pump)
	}
	if Dig(out, "counts", "bacnet_device_levels") != 4.0 || Dig(out, "counts", "device_level_mismatch") != 3.0 {
		t.Errorf("counts = %v", out["counts"])
	}
}

func TestOverrideAuditTimedOverrideOnABacnetPointSaysTheDeviceKeepsIt(t *testing.T) {
	t.Parallel()
	r := oaDeviceRig(t, "slot:/Folder/Valve,20.0 {ok} @ 8,24-Nov-26 6:00 PM CST,priorityArray=s:bac=8\n"+
		"slot:/Folder/Fan,20.0 {ok} @ 8,null,priorityArray=s:bac=8\n")
	out := r.Srv.OK("n4_override_audit", Args{})
	if note, _ := oaEntry(t, out, "Valve")["device_note"].(string); !strings.Contains(note, "if this expires while the station is down, the device keeps it") {
		t.Errorf("Valve device_note = %v", oaEntry(t, out, "Valve"))
	}
	if _, has := oaEntry(t, out, "Fan")["device_note"]; has {
		t.Errorf("a permanent override has no timer to expire: %v", oaEntry(t, out, "Fan"))
	}
}

func TestOverrideAuditLeavesAWritableWithoutTheFacetUnchanged(t *testing.T) {
	t.Parallel()
	r := oaDeviceRig(t, "slot:/Folder/Fan,75.0 {ok} @ 8,null,units=u:percent\n"+
		"slot:/Folder/Pump,1.0 {ok} @ 8,null,\n")
	out := r.Srv.OK("n4_override_audit", Args{})
	for _, name := range []string{"Fan", "Pump"} {
		e := oaEntry(t, out, name)
		for _, k := range []string{"device_level", "level_mismatch", "device_note"} {
			if _, has := e[k]; has {
				t.Errorf("%s has %s: %v", name, k, e)
			}
		}
	}
	if len(objects(out["device_level_mismatches"])) != 0 || Dig(out, "counts", "bacnet_device_levels") != 0.0 {
		t.Errorf("out = %v", out)
	}
}

// A facet the tool cannot read as a level is null with a note: never a guess.
func TestOverrideAuditSaysSoWhenTheDeviceLevelCannotBeRead(t *testing.T) {
	t.Parallel()
	r := oaDeviceRig(t, "slot:/Folder/Fan,75.0 {ok} @ 8,null,priorityArray=s:none\n")
	out := r.Srv.OK("n4_override_audit", Args{})
	fan := oaEntry(t, out, "Fan")
	if v, has := fan["device_level"]; !has || v != nil || fan["level_mismatch"] != nil ||
		!strings.Contains(fan["device_note"].(string), "priorityArray") || len(objects(out["device_level_mismatches"])) != 0 {
		t.Errorf("Fan = %v, mismatches %v", fan, out["device_level_mismatches"])
	}
}

// A station that refuses the facets column still gets the audit it always had: asked again without
// it, with a note that no device level was read. The routes answer only the query that has no
// facets column, as a station that refuses the column would.
func TestOverrideAuditFallsBackWhenTheStationRefusesTheFacetsColumn(t *testing.T) {
	t.Parallel()
	r, sv, _ := oaRig(t, oaNumeric, oaBoolean)
	routeOrds(sv,
		boxstation.OrdRoute{Needle: "overrideExpiration from control:NumericWritable", Body: []byte(oaNumeric)},
		boxstation.OrdRoute{Needle: "overrideExpiration from control:BooleanWritable", Body: []byte(oaBoolean)},
		boxstation.OrdRoute{Needle: "overrideExpiration from control:EnumWritable", Body: []byte(oaNoRows)},
		boxstation.OrdRoute{Needle: "overrideExpiration from control:StringWritable", Body: []byte(oaNoRows)},
		boxstation.OrdRoute{Needle: "schedule:ControlSchedule", Body: []byte("Slot Path,Handle\n")})
	out := r.Srv.OK("n4_override_audit", Args{})
	notes := fmt.Sprint(out["notes"])
	if len(objects(out["overrides"])) != 4 || Dig(out, "counts", "unreadable") != 0.0 ||
		strings.Count(notes, "refused the facets column") != 1 || Dig(out, "counts", "bacnet_device_levels") != 0.0 {
		t.Errorf("out = %v", out)
	}
	if _, has := oaEntry(t, out, "Fan")["device_level"]; has {
		t.Errorf("Fan = %v", oaEntry(t, out, "Fan"))
	}
}
