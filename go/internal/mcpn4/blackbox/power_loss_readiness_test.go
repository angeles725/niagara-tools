package blackbox

// n4_power_loss_readiness (#1307): the DataRecoveryService state of a controller and the warnings its
// settings alone prove. Read-only, one slot load; a Supervisor answers not_applicable.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const plTypeDRS = "platDataRecovery:DataRecoveryService"

// plDefaults are the DataRecoveryService slots at their declared defaults (a load leaves them out).
func plDefaults() []any {
	p := func(name, typ, def string) any {
		return dfxProp(name, map[string]any{"nm": "p", "t": typ, "v": def})
	}
	return []any{p("enabled", "baja:Boolean", "true"), p("dataRecoveryStatus", "baja:String", "Disabled"),
		p("lastStationSave", "baja:String", "null"), p("lastStationSaveSuccessful", "baja:Boolean", "false"),
		p("persistentStorageSize", "baja:Integer", "0"), p("tooManySaves", "baja:Boolean", "false"),
		p("stationSaveLimit", "baja:Integer", "3"), p("alertOnReplay", "baja:Boolean", "false")}
}

// plRig is a servlet rig whose PlatformServices holds a QNX controller's SystemService and, unless
// noService, a DataRecoveryService of type plTypeDRS that carries slots (name: type, value) and declares
// plDefaults for the rest.
func plRig(t *testing.T, class string, noService bool, slots map[string][2]string) *Rig {
	t.Helper()
	r, _ := servletRig(t, nil)
	shxSystemService(r.Station, map[string][2]string{"stationName": {"baja:String", "LabStation"}})
	contract := svcBase
	if class == svcQnx {
		contract = append(append([]svcSlot{}, svcBase...), svcController...)
	}
	pfService(r, class, contract, nil)
	r.Station.SetRegistry(map[string]any{
		class:     map[string]any{"p": "baja:Component", "c": svcContract(contract)},
		plTypeDRS: map[string]any{"p": "baja:Component", "c": plDefaults()}, "baja:Component": map[string]any{}})
	if !noService {
		r.Station.Do(func(st *boxstation.Station) {
			drs := st.Component(st.Root().Child("Services").Child("PlatformServices"), "DataRecoveryService", plTypeDRS, "")
			for name, tv := range slots {
				drs.Children = append(drs.Children, &boxstation.Node{Name: name, Type: tv[0], Value: tv[1], Flags: boolFlags(tv)})
			}
		})
	}
	return r
}

// svcContract is the registry entries of a SystemService contract.
func svcContract(contract []svcSlot) []any {
	props := []any{}
	for _, s := range contract {
		var def map[string]any
		if s.def != "" {
			def = map[string]any{"nm": "p", "t": s.typ, "v": s.def}
		}
		props = append(props, dfxProp(s.name, def))
	}
	return props
}

// plReady is a service that is running: status Ready, the last save good, 100 of its store used.
var plReady = map[string][2]string{"dataRecoveryStatus": {"baja:String", "Ready"}, "lastStationSave": {"baja:String", "2026-11-30T10:00:00.000-06:00"},
	"lastStationSaveSuccessful": {"baja:Boolean", "true"}, "persistentStorageSize": {"baja:Integer", "100"}}

func plWith(more map[string][2]string) map[string][2]string { return pfWith(plReady, more) }

func plRun(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_power_loss_readiness", args)
}

func plWarnings(out map[string]any) []string {
	var ids []string
	for _, w := range objects(out["warnings"]) {
		ids = append(ids, w["id"].(string))
	}
	return ids
}

func TestPowerLossReadinessOfAReadyControllerWithTheDefaultsHasOneWarningAlertOnReplay(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plReady)
	out := plRun(r, nil)
	if out["status"] != "ok" || out["host_class"] != "controller" || fmt.Sprint(plWarnings(out)) != "[alert_on_replay_off]" {
		t.Fatalf("status %v host %v warnings %v", out["status"], out["host_class"], out["warnings"])
	}
	slots := out["slots"].(map[string]any)
	want := map[string]any{"enabled": true, "dataRecoveryStatus": "Ready", "lastStationSave": "2026-11-30T10:00:00.000-06:00",
		"lastStationSaveSuccessful": true, "persistentStorageSize": 100.0, "tooManySaves": false, "stationSaveLimit": 3.0, "alertOnReplay": false}
	for name, v := range want {
		if slots[name] != v {
			t.Errorf("slots[%s] = %v, want %v", name, slots[name], v)
		}
	}
	if w := objects(out["warnings"])[0]; !strings.Contains(w["source"].(string), "BDataRecoveryService.java:661-670") {
		t.Errorf("warning source = %v", w["source"])
	}
}

func TestPowerLossReadinessWarnsOfAServiceThatIsNotReady(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plWith(map[string][2]string{"dataRecoveryStatus": {"baja:String", "Fault"}, "alertOnReplay": {"baja:Boolean", "true"}}))
	out := plRun(r, nil)
	if fmt.Sprint(plWarnings(out)) != "[status_not_ready]" || !strings.Contains(objects(out["warnings"])[0]["text"].(string), "Fault") {
		t.Errorf("warnings = %v", out["warnings"])
	}
}

func TestPowerLossReadinessWarnsOfTooManySaves(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plWith(map[string][2]string{"tooManySaves": {"baja:Boolean", "true"}, "alertOnReplay": {"baja:Boolean", "true"}}))
	out := plRun(r, nil)
	if fmt.Sprint(plWarnings(out)) != "[too_many_saves]" || !strings.Contains(objects(out["warnings"])[0]["source"].(string), "2370-2387") {
		t.Errorf("warnings = %v", out["warnings"])
	}
}

func TestPowerLossReadinessWarnsWhenTheStoreIsAbove75PercentOfTheCapTheCallerGives(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plWith(map[string][2]string{"persistentStorageSize": {"baja:Integer", "800"}, "alertOnReplay": {"baja:Boolean", "true"}}))
	out := plRun(r, Args{"storage_cap": 1000})
	if fmt.Sprint(plWarnings(out)) != "[storage_near_limit]" || out["storage_percent"] != 80.0 || !strings.Contains(objects(out["warnings"])[0]["source"].(string), ":796") {
		t.Errorf("percent %v warnings %v", out["storage_percent"], out["warnings"])
	}
	if out := plRun(plRig(t, svcQnx, false, plWith(map[string][2]string{"persistentStorageSize": {"baja:Integer", "700"}, "alertOnReplay": {"baja:Boolean", "true"}})),
		Args{"storage_cap": 1000}); len(plWarnings(out)) != 0 || out["storage_percent"] != 70.0 {
		t.Errorf("70 percent: %v", out["warnings"])
	}
}

func TestPowerLossReadinessWithNoCapGivesNoPercentAndSaysSoInsteadOfGuessing(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plWith(map[string][2]string{"persistentStorageSize": {"baja:Integer", "800"}, "alertOnReplay": {"baja:Boolean", "true"}}))
	out := plRun(r, nil)
	if out["storage_percent"] != nil || out["storage_percent_note"] == nil || len(plWarnings(out)) != 0 {
		t.Errorf("storage_percent %v note %v warnings %v", out["storage_percent"], out["storage_percent_note"], out["warnings"])
	}
}

func TestPowerLossReadinessOnAControllerWithNoServiceWarnsAndSaysWhatQualifiesAHost(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, true, nil)
	out := plRun(r, nil)
	if out["status"] != "no_service" || fmt.Sprint(plWarnings(out)) != "[no_service_on_controller]" {
		t.Fatalf("reply = %v", out)
	}
	if text := objects(out["warnings"])[0]["text"].(string); !strings.Contains(text, "/dev/chunkfs") || !strings.Contains(text, "licence") {
		t.Errorf("text = %q", text)
	}
}

func TestPowerLossReadinessOnASupervisorIsNotApplicableAndNotAnError(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcWin32, true, nil)
	out := plRun(r, nil)
	if out["status"] != "not_applicable" || out["host_class"] != "supervisor" || len(plWarnings(out)) != 0 ||
		!strings.Contains(out["reason"].(string), "Supervisor") {
		t.Errorf("reply = %v", out)
	}
}

func TestPowerLossReadinessLeavesASlotTheStationDoesNotReturnNullWithANote(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plReady)
	r.Station.SetRegistry(map[string]any{plTypeDRS: map[string]any{"p": "baja:Component", "c": []any{
		dfxProp("enabled", map[string]any{"nm": "p", "t": "baja:Boolean", "v": "true"})}}, "baja:Component": map[string]any{}})
	out := plRun(r, nil)
	slots, notes := out["slots"].(map[string]any), out["slot_notes"].(map[string]any)
	if slots["alertOnReplay"] != nil || notes["alertOnReplay"] == nil || slots["enabled"] != true {
		t.Errorf("slots %v notes %v", slots, notes)
	}
	for _, id := range plWarnings(out) {
		if id == "alert_on_replay_off" {
			t.Errorf("a slot the station did not return was taken as false")
		}
	}
}

func TestPowerLossReadinessIsReadOnlyMakesOneSlotLoadAndPointsAtTheReadmeAndTheSpyPage(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plReady)
	plRun(r, nil) // the first call also reads the type contracts
	var loads []string
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		if text := fmt.Sprint(frame["m"]); strings.Contains(text, "sck:loadSlots") {
			loads = append(loads, text)
		}
		return 0, nil
	})
	out := plRun(r, nil)
	if len(loads) != 1 {
		t.Errorf("slot loads = %d, want 1", len(loads))
	}
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s", key)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
	note, _ := out["loss_window_note"].(string)
	for _, needle := range []string{"Non-Critical", "three recorded spaces", "README"} {
		if !strings.Contains(note, needle) {
			t.Errorf("loss_window_note lacks %q: %s", needle, note)
		}
	}
	if detail, _ := out["detail_view"].(string); !strings.Contains(detail, "sysManagers/dataRecoveryManager") || !strings.Contains(detail, "n4_spy_page") {
		t.Errorf("detail_view = %q", detail)
	}
}
