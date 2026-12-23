package blackbox

// n4_restore_facts (#1301): the station-side facts a restore of a backup file is checked against, in one
// object built from the reads of n4_station_health (the SystemService), n4_station_runtime (the module
// manager page) and n4_license_info (the licence manager page), with no read of its own. Read-only.

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// rsRig is a connected servlet rig whose SystemService has the host slots, whose module manager page
// is the recorded one (six parts) and whose licence page is the recorded one.
func rsRig(t *testing.T, slots map[string][2]string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	if slots != nil {
		shxSystemService(r.Station, slots)
	}
	shxServeSpy(sv, rtModules, boxstation.SpyPage{Body: shxSpyFixture(t, "module-manager.html")})
	shxServeSpy(sv, licPath, boxstation.SpyPage{Body: licRecorded(t)})
	return r, sv
}

var rsHost = map[string][2]string{"stationName": {"baja:String", "LabStation"}, "hostId": {"baja:String", "Lab-0000-0000-0000-0000"},
	"model": {"baja:String", "TITAN"}, "niagaraVersion": {"baja:String", "4.14.0.162"}, "osName": {"baja:String", "QNX"},
	"javaVmVersion": {"baja:String", "25.0"}}

func rsFacts(r *Rig) map[string]any { r.T.Helper(); return r.Srv.OK("n4_restore_facts", nil) }

func TestRestoreFactsCarriesTheHostTheModulesAndTheLicence(t *testing.T) {
	t.Parallel()
	r, _ := rsRig(t, rsHost)
	out := rsFacts(r)
	host := out["host"].(map[string]any)
	for k, want := range map[string]any{"host_id": "Lab-0000-0000-0000-0000", "model": "TITAN", "os_name": "QNX", "niagara_version": "4.14.0.162",
		"java_vm_version": "25.0"} {
		if host[k] != want {
			t.Errorf("host[%s] = %v, want %v", k, host[k], want)
		}
	}
	mods := out["modules"].(map[string]any)
	list := objects(mods["list"])
	if mods["count"] != 6.0 || len(list) != 6 || list[0]["version"] == nil || list[0]["vendor"] == nil {
		t.Fatalf("modules = %v", mods)
	}
	names := []string{}
	for _, m := range list {
		names = append(names, m["name"].(string))
	}
	if !sort.StringsAreSorted(names) {
		t.Errorf("modules are not sorted by name: %v", names)
	}
	lic := out["licence"].(map[string]any)
	if lic["host_id"] != "Lab-0000-0000-0000-0000" || lic["brand"] != "LabBrand" || asJSONText(t, lic["nearest_expiry"]) !=
		`{"expires":"2027-03-31","kind":"license","name":"VendorA.license"}` {
		t.Errorf("licence = %v", lic)
	}
}

func TestRestoreFactsLeavesAFactTheStationDoesNotReturnNullWithANoteAndNeverGuesses(t *testing.T) {
	t.Parallel()
	slots := map[string][2]string{"hostId": {"baja:String", "Lab-0000-0000-0000-0000"}, "niagaraVersion": {"baja:String", "4.14.0.162"}}
	r, _ := rsRig(t, slots) // no model, osName or javaVmVersion
	host := rsFacts(r)["host"].(map[string]any)
	for _, k := range []string{"model", "os_name", "os_version", "architecture", "nre_version", "java_vm_version"} {
		if host[k] != nil || host[k+"_note"] == nil {
			t.Errorf("host[%s] = %v, note %v", k, host[k], host[k+"_note"])
		}
	}
	if host["host_id"] != "Lab-0000-0000-0000-0000" {
		t.Errorf("host = %v", host)
	}
}

func TestRestoreFactsIsSortedAndStableBetweenTwoCalls(t *testing.T) {
	t.Parallel()
	r, _ := rsRig(t, rsHost)
	first, second := asJSONText(t, rsFacts(r)), asJSONText(t, rsFacts(r))
	if first != second {
		t.Errorf("two calls differ:\n%s\n%s", first, second)
	}
	if strings.Contains(first, "elapsed_ms") {
		t.Errorf("a timing makes the object unstable: %s", first)
	}
}

func TestRestoreFactsMakesOnlyTheReadsOfTheThreeTools(t *testing.T) {
	t.Parallel()
	r, sv := rsRig(t, rsHost)
	rsFacts(r) // the first call also reads the type contracts, once per session
	before := len(shxSpyRequests(sv))
	var loads []string
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		if text := fmt.Sprint(frame["m"]); strings.Contains(text, "sck:loadSlots") {
			loads = append(loads, text)
		}
		return 0, nil
	})
	rsFacts(r)
	pages := shxSpyRequests(sv)[before:]
	if len(loads) != 1 || len(pages) != 2 || !strings.Contains(pages[0], rtModules) || !strings.Contains(pages[1], licPath) {
		t.Errorf("slot loads %d, pages %v: want the SystemService load, the module manager and the licence manager", len(loads), pages)
	}
	if ords := ordRequests(sv); len(ords) != 0 {
		t.Errorf("a BQL or file read: %v", ords)
	}
}

func TestRestoreFactsSaysWhichGroupItCouldNotReadAndStillGivesTheOthers(t *testing.T) {
	t.Parallel()
	r, sv := rsRig(t, rsHost)
	shxServeSpy(sv, licPath, boxstation.SpyPage{Status: 404})
	shxServeSpy(sv, rtModules, boxstation.SpyPage{Status: 403})
	out := rsFacts(r)
	if lic := out["licence"].(map[string]any); lic["status"] == "ok" || lic["host_id"] != nil || lic["note"] == nil {
		t.Errorf("licence = %v", lic)
	}
	if mods := out["modules"].(map[string]any); mods["status"] == "ok" || mods["list"] != nil {
		t.Errorf("modules = %v", mods)
	}
	if out["host"].(map[string]any)["host_id"] != "Lab-0000-0000-0000-0000" {
		t.Errorf("host = %v", out["host"])
	}
}

func TestRestoreFactsStatesWhatTheFactsCannotShowAndTheManifestComparisonIsTheReaders(t *testing.T) {
	t.Parallel()
	r, _ := rsRig(t, rsHost)
	out := rsFacts(r)
	note, _ := out["note"].(string)
	for _, needle := range []string{"manifest", "platform", "does not compare"} {
		if !strings.Contains(note, needle) {
			t.Errorf("note lacks %q: %s", needle, note)
		}
	}
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s", key)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
}
