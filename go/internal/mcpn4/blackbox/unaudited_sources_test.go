package blackbox

// n4_unaudited_sources (#1218): the configured things that change the station with no audit record
// (a record needs a user in the Context at the slot map). One BQL per type, one link scan; a type that
// answers no rows is count 0, a read that fails is not_checked and never 0. Read-only.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	unsUserSync = "niagaraDriver:NiagaraUserDeviceExt"
	unsImport   = "driver:ScheduleImportExt"
	unsSched    = "schedule:ControlSchedule"
	unsProgram  = "program:Program"
	unsAnalog   = "bacnet:BacnetAnalogWritableDescriptor"
	unsBinary   = "bacnet:BacnetBinaryWritableDescriptor"
	unsMulti    = "bacnet:BacnetMultiStateWritableDescriptor"
)

// unsRoutes answers each type's query with the rows given (header only: none); a type missing from
// rows is not answered at all (the station refuses it).
func unsRoutes(sv *boxstation.Servlets, rows map[string]string) {
	routes := []boxstation.OrdRoute{}
	for typ, body := range rows {
		routes = append(routes, boxstation.OrdRoute{Needle: "from " + typ, Body: []byte(body)})
	}
	routeOrds(sv, routes...)
}

// unsFull has one item of each queried group and one that must not be listed beside it.
func unsFull() map[string]string {
	return map[string]string{
		unsUserSync: "Slot Path,Sync In Enabled\nslot:/Drivers/Net/Remote/Users,true\nslot:/Drivers/Net/Other/Users,false\n",
		unsImport:   "Slot Path\nslot:/Drivers/Net/Remote/Schedules\n",
		unsSched:    "Slot Path,Cleanup\nslot:/Folder/Sched,true\nslot:/Folder/Bare,true\nslot:/Folder/Keep,false\n",
		unsProgram:  "Slot Path\nslot:/Folder/Prog\n",
		unsAnalog:   "Slot Path\nslot:/Folder/Export\n",
		unsBinary:   "Slot Path\n",
		unsMulti:    "Slot Path\n",
	}
}

// unsRig is a servlet rig whose station answers rows; Sched has two special events, Bare none, and
// Src is linked into the action fire of Handler and into the property in1 of Plain.
func unsRig(t *testing.T, rows map[string]string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	for _, name := range []string{"Sched", "Bare"} {
		s := r.Add("3", name, "schedule:BooleanSchedule")
		day := r.Add(s.Handle, "schedule", "schedule:DaySchedule")
		events := r.Add(day.Handle, "specialEvents", "schedule:SpecialEvents")
		if name == "Sched" {
			r.Add(events.Handle, "Xmas", "schedule:CompositeSchedule")
			r.Add(events.Handle, "Easter", "schedule:CompositeSchedule")
		}
	}
	src, handler, plain := r.Add("3", "Src", ""), r.Add("3", "Handler", "test:Handler"), r.Add("3", "Plain", "")
	r.Link(src, "out", handler, "fire")
	r.Link(src, "out", plain, "in1")
	r.Station.SetRegistry(map[string]any{"test:Handler": map[string]any{"c": []any{
		map[string]any{"st": "a", "n": "fire"}, map[string]any{"st": "p", "n": "in1"}}}})
	unsRoutes(sv, rows)
	return r, sv
}

func unsRun(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_unaudited_sources", args)
}

func unsGroup(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	g, ok := out["groups"].(map[string]any)[name].(map[string]any)
	if !ok {
		t.Fatalf("group %s = %v", name, out["groups"])
	}
	return g
}

// unsWant fails unless the group read ok with count items listing exactly the ORDs given.
func unsWant(t *testing.T, out map[string]any, name string, count float64, ords ...string) map[string]any {
	t.Helper()
	g := unsGroup(t, out, name)
	got := []string{}
	for _, o := range field(g["items"], "ord") {
		s, _ := o.(string)
		got = append(got, s)
	}
	if g["count"] != count || strings.Join(got, "|") != strings.Join(ords, "|") || g["more"] != false {
		t.Errorf("%s = %v, want count %v items %q", name, g, count, ords)
	}
	return g
}

func TestUnauditedSourcesListsOneItemOfEachGroupWithItsFact(t *testing.T) {
	t.Parallel()
	r, _ := unsRig(t, unsFull())
	out := unsRun(r, nil)
	unsWant(t, out, "user_sync_in", 1, "station:|slot:/Drivers/Net/Remote/Users")
	unsWant(t, out, "schedule_imports", 1, "station:|slot:/Drivers/Net/Remote/Schedules")
	unsWant(t, out, "schedules_cleanup", 1, "station:|slot:/Folder/Sched")
	unsWant(t, out, "programs", 1, "station:|slot:/Folder/Prog")
	exp := unsWant(t, out, "bacnet_exports", 1, "station:|slot:/Folder/Export")
	if f, _ := objects(exp["items"])[0]["fact"].(string); !strings.Contains(f, "audited as the user `BACnet`") {
		t.Errorf("bacnet fact = %q", f)
	}
	links := unsWant(t, out, "links_into_actions", 1, "station:|slot:/Folder/Handler")
	if it := objects(links["items"])[0]; it["slot"] != "fire" || it["source"] != "station:|slot:/Folder/Src" {
		t.Errorf("link item = %v", it)
	}
	for _, name := range []string{"user_sync_in", "schedule_imports", "schedules_cleanup", "programs"} {
		if f, _ := objects(unsGroup(t, out, name)["items"])[0]["fact"].(string); f == "" {
			t.Errorf("%s has no fact", name)
		}
	}
	if status := out["status"]; status != "ok" {
		t.Errorf("status = %v", status)
	}
}

func TestUnauditedSourcesOnAStationWithNoneGivesCountZero(t *testing.T) {
	t.Parallel()
	rows := unsFull()
	for typ := range rows {
		rows[typ] = "Slot Path,X\n"
	}
	r, _ := unsRig(t, rows)
	r.Station.SetRegistry(map[string]any{})
	out := unsRun(r, nil)
	for _, name := range []string{"user_sync_in", "schedule_imports", "schedules_cleanup", "programs", "bacnet_exports"} {
		unsWant(t, out, name, 0)
	}
}

func TestUnauditedSourcesAFailedQueryLeavesTheOtherGroupsAnswered(t *testing.T) {
	t.Parallel()
	rows := unsFull()
	delete(rows, unsProgram)
	r, _ := unsRig(t, rows)
	out := unsRun(r, nil)
	g := unsGroup(t, out, "programs")
	if g["status"] != "not_checked" || g["count"] != nil || g["reason"] == nil {
		t.Errorf("programs = %v", g)
	}
	unsWant(t, out, "user_sync_in", 1, "station:|slot:/Drivers/Net/Remote/Users")
	unsWant(t, out, "schedule_imports", 1, "station:|slot:/Drivers/Net/Remote/Schedules")
}

func TestUnauditedSourcesABacnetTypeThatFailsIsNamedAndTheOthersAreCounted(t *testing.T) {
	t.Parallel()
	rows := unsFull()
	delete(rows, unsBinary)
	r, _ := unsRig(t, rows)
	g := unsGroup(t, unsRun(r, nil), "bacnet_exports")
	if g["count"] != 1.0 || g["status"] != "partial" || len(g["not_checked_types"].([]any)) != 1 || g["not_checked_types"].([]any)[0] != unsBinary {
		t.Errorf("bacnet_exports = %v", g)
	}
}

func TestUnauditedSourcesInboundPointsShipNotCheckedBecauseTheirTypesAreNotConfirmed(t *testing.T) {
	t.Parallel()
	r, _ := unsRig(t, unsFull())
	g := unsGroup(t, unsRun(r, nil), "null_context_inbound")
	if g["status"] != "not_checked" || g["reason"] != "type not confirmed" || g["count"] != nil {
		t.Errorf("null_context_inbound = %v", g)
	}
}

func TestUnauditedSourcesLimitCutsTheItemsAndSaysThereIsMore(t *testing.T) {
	t.Parallel()
	rows := unsFull()
	rows[unsProgram] = "Slot Path\nslot:/Folder/P1\nslot:/Folder/P2\nslot:/Folder/P3\n"
	r, _ := unsRig(t, rows)
	g := unsGroup(t, unsRun(r, Args{"limit": 2}), "programs")
	if g["count"] != 3.0 || len(g["items"].([]any)) != 2 || g["more"] != true {
		t.Errorf("programs = %v", g)
	}
}

func TestUnauditedSourcesAsksOneQueryPerTypeAndOneLinkScanAndNamesWhatTheListIs(t *testing.T) {
	t.Parallel()
	r, sv := unsRig(t, unsFull())
	out := unsRun(r, nil)
	asked := strings.Join(ordRequests(sv), "\n")
	for _, typ := range []string{unsUserSync, unsImport, unsSched, unsProgram, unsAnalog, unsBinary, unsMulti} {
		if n := strings.Count(asked, "from "+typ); n != 1 {
			t.Errorf("%s asked %d times", typ, n)
		}
	}
	note, _ := out["note"].(string)
	if !strings.Contains(note, "not faults") || strings.Contains(strings.ToLower(note), "complian") {
		t.Errorf("note = %q", note)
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
