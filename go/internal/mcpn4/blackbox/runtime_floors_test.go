package blackbox

// n4_station_runtime check_floors (#1275): for each loaded module that is not a Tridium module,
// the floors its manifest declares against the installed versions. The pages are built from the
// layout the issue describes (a module object page with a Dependencies table: Module, Vendor,
// Version); no station has been read for it, so the layout is an assumption pinned here.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const floorsList = "<html><body><table><tr><th>Module</th><th>Vendor</th><th>Version</th></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/LabDash'>LabDash-rt</a></td><td>LabVendor</td><td>1.0.0</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/LabDash'>LabDash-ux</a></td><td>LabVendor</td><td>1.0.0</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/Exact'>Exact-rt</a></td><td>LabVendor</td><td>2.0</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/baja'>baja</a></td><td>Tridium</td><td>4.14.0.162</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/web'>web-rt</a></td><td>Tridium</td><td>4.14.0.162</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/control'>control-rt</a></td><td>Tridium</td><td>4.14.0.162</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/file'>file-rt</a></td><td>Tridium</td><td>4.14.0.162</td></tr>" +
	"<tr><td><a href='/ord?spy:/sysManagers/moduleManager/net'>net-rt</a></td><td>Tridium</td><td>4.14.0.162</td></tr>" +
	"</table></body></html>"

// floorsPage is a module object page: its Dependencies table of name, vendor and floor rows.
func floorsPage(rows ...[3]string) string {
	var b strings.Builder
	b.WriteString("<html><body><table><tr><th>Dependencies</th></tr><tr><th>Module</th><th>Vendor</th><th>Version</th></tr>")
	for _, r := range rows {
		b.WriteString("<tr><td>" + r[0] + "</td><td>" + r[1] + "</td><td>" + r[2] + "</td></tr>")
	}
	return b.String() + "</table></body></html>"
}

func floorsRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := rtRig(t, "")
	shxServeSpy(sv, rtModules, boxstation.SpyPage{Body: []byte(floorsList)})
	shxServeSpy(sv, rtModules+"/LabDash", boxstation.SpyPage{Body: []byte(floorsPage(
		[3]string{"baja", "Tridium", "4.14"}, [3]string{"web-rt", "Tridium", "4.15.6"}, [3]string{"control-rt", "Tridium", "4.14.0.162"},
		[3]string{"file-rt", "Tridium", "4.10"}, [3]string{"net-rt", "Tridium", ""}, [3]string{"gone-rt", "Tridium", "4.14"}))})
	shxServeSpy(sv, rtModules+"/Exact", boxstation.SpyPage{Body: []byte(floorsPage([3]string{"baja", "Tridium", "4.14.0.162"}))})
	return r, sv
}

func verdicts(floors map[string]any, module string) map[string]any {
	for _, m := range objects(floors["modules"]) {
		if m["module"] == module {
			got := map[string]any{}
			for _, d := range objects(m["dependencies"]) {
				got[d["name"].(string)] = d["verdict"]
			}
			return got
		}
	}
	return nil
}

func TestStationRuntimeCheckFloorsNamesBlockedLooseAndUnpinned(t *testing.T) {
	t.Parallel()
	r, sv := floorsRig(t)
	out := r.Srv.OK("n4_station_runtime", Args{"check_floors": true})
	floors := out["dependency_floors"].(map[string]any)
	if floors["status"] != "ok" {
		t.Fatalf("dependency_floors = %v", floors)
	}
	want := map[string]any{"baja": "ok", "web-rt": "blocked", "control-rt": "ok", "file-rt": "loose", "net-rt": "unpinned", "gone-rt": "not_loaded"}
	if got := verdicts(floors, "LabDash"); !reflect.DeepEqual(got, want) {
		t.Errorf("LabDash = %v", got)
	}
	if got := verdicts(floors, "Exact"); !reflect.DeepEqual(got, map[string]any{"baja": "ok"}) {
		t.Errorf("an exact floor is not clean: %v", got)
	}
	wantBlocked := []map[string]any{{"module": "LabDash", "dependency": "web-rt", "floor": "4.15.6", "installed": "4.14.0.162"}}
	if got := objects(floors["blocked"]); !reflect.DeepEqual(got, wantBlocked) {
		t.Errorf("blocked = %v", got)
	}
	if got := objects(floors["loose"]); len(got) != 1 || got[0]["dependency"] != "file-rt" || got[0]["floor"] != "4.10" {
		t.Errorf("loose = %v", got)
	}
	if got := objects(floors["unpinned"]); len(got) != 1 || got[0]["dependency"] != "net-rt" {
		t.Errorf("unpinned = %v", got)
	}
	// each module page once (LabDash holds two parts), no Tridium module page
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/sysInfo", "/ord?spy:/sysManagers/moduleManager",
		"/ord?spy:/sysManagers/moduleManager/LabDash", "/ord?spy:/sysManagers/moduleManager/Exact"})
}

func TestStationRuntimeWithoutCheckFloorsIsUnchangedAndReadsNoModulePage(t *testing.T) {
	t.Parallel()
	r, sv := floorsRig(t)
	out := r.Srv.OK("n4_station_runtime", nil)
	if _, has := out["dependency_floors"]; has {
		t.Errorf("a call without check_floors carries dependency_floors: %v", out["dependency_floors"])
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/sysInfo", "/ord?spy:/sysManagers/moduleManager"})
	out = r.Srv.OK("n4_station_runtime", Args{"check_floors": false})
	if _, has := out["dependency_floors"]; has {
		t.Errorf("check_floors false carries dependency_floors")
	}
}

func TestStationRuntimeCheckFloorsLeavesAModulePageTheStationRefusesUnchecked(t *testing.T) {
	t.Parallel()
	r, sv := floorsRig(t)
	shxServeSpy(sv, rtModules+"/LabDash", boxstation.SpyPage{Status: 403})
	shxServeSpy(sv, rtModules+"/Exact", boxstation.SpyPage{Body: []byte("<html><body><p>no table here</p></body></html>")})
	floors := r.Srv.OK("n4_station_runtime", Args{"check_floors": true})["dependency_floors"].(map[string]any)
	unchecked := objects(floors["unchecked"])
	if len(unchecked) != 2 || unchecked[0]["module"] != "LabDash" || unchecked[1]["module"] != "Exact" ||
		!strings.Contains(unchecked[0]["reason"].(string), "forbidden") || !strings.Contains(unchecked[1]["reason"].(string), "Dependencies table") {
		t.Errorf("unchecked = %v", unchecked)
	}
	if len(objects(floors["blocked"])) != 0 || floors["note"] == nil || !strings.Contains(floors["note"].(string), "unchecked") {
		t.Errorf("blocked %v, note %v", floors["blocked"], floors["note"])
	}
}

func TestStationRuntimeCheckFloorsIsUnavailableWhenTheModuleListIsNot(t *testing.T) {
	t.Parallel()
	r, sv := floorsRig(t)
	shxServeSpy(sv, rtModules, boxstation.SpyPage{Status: 403})
	out := r.Srv.OK("n4_station_runtime", Args{"check_floors": true})
	floors := out["dependency_floors"].(map[string]any)
	if floors["status"] != "unavailable" || floors["note"] == nil || out["loaded_modules"].(map[string]any)["status"] != "forbidden" {
		t.Errorf("dependency_floors = %v", floors)
	}
}
