package livewrite

import (
	"bytes"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func goodPlan(t *testing.T) *plan {
	t.Helper()
	spec, err := decode([]byte(goodSpec))
	if err != nil {
		t.Fatal(err)
	}
	return derive(spec)
}

// Rule: the fixture calls are the shell script's, key by key and in its order: connect, the folder, each point, the slot
// values, then ONE link batch; nothing destructive is part of them.
func TestCallsUpAreTheFixtureInOrder(t *testing.T) {
	want := []string{
		`{"tool":"n4_connect","args":{"station":"NAME","expected_station":"NAME"}}`,
		`{"tool":"n4_create_component","write":true,"args":{"parent_ord":"station:|slot:/Drivers","name":"Fx","type":"baja:Folder"}}`,
		`{"tool":"n4_create_component","write":true,"args":{"parent_ord":"station:|slot:/Drivers/Fx","name":"a","type":"control:NumericWritable"}}`,
		`{"tool":"n4_set_slot","write":true,"args":{"writes":[{"ord":"station:|slot:/Drivers/Fx/a","slot":"s","value":"1","value_type":"baja:Double"}]}}`,
		`{"tool":"n4_create_link","write":true,"args":{"links":[{"source_ord":"station:|slot:/Drivers/Fx/a","source_slot":"out","target_ord":"station:|slot:/Facade/X","target_slot":"in"}]}}`,
	}
	got := goodPlan(t).callsUp("NAME")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Rule: the start and end state read the scratch parent, every link target and every watch entry once, then the parent's children.
func TestCallsSnapshotReadsTheWatchedState(t *testing.T) {
	want := []string{
		`{"tool":"n4_connect","args":{"station":"S","expected_station":"S"}}`,
		`{"tool":"n4_list_links","args":{"ord":"station:|slot:/Drivers","depth":2}}`,
		`{"tool":"n4_list_links","args":{"ord":"station:|slot:/Facade/X","depth":2}}`,
		`{"tool":"n4_navigate","args":{"ord":"station:|slot:/Drivers","depth":1}}`,
	}
	if got := goodPlan(t).callsSnapshot("S"); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s", strings.Join(got, "\n"))
	}
}

// Rule: a scratch parent of / and one that ends in / both give a clean path; the targets and watch list are sorted and distinct.
func TestDerivedPaths(t *testing.T) {
	for parent, want := range map[string]string{"/": "/Fx", "/Drivers": "/Drivers/Fx", "/Drivers/": "/Drivers/Fx"} {
		spec := edit(t, `"parent":"/Drivers"`, `"parent":"`+parent+`"`)
		if got := derive(spec).scrPath; got != want {
			t.Errorf("parent %q: path %q, want %q", parent, got, want)
		}
	}
	spec := edit(t, `"checks"`, `"watch":["/B","/A","/B"],"checks"`)
	if got := strings.Join(derive(spec).watch, " "); got != "/A /B /Drivers /Facade/X" {
		t.Errorf("watch %q", got)
	}
}

// Rule: the dry run prints the plan with the program's prefix, contacts nothing and, with --show-calls, the fixture calls.
func TestDryRunPrintsThePlan(t *testing.T) {
	var out, errb bytes.Buffer
	l := &lwc{s: cli.Stdio{Out: &out, Err: &errb}, plan: goodPlan(t)}
	l.opt.showCalls, l.opt.station = true, "Lab=https://x"
	l.printPlan()
	for _, want := range []string{
		"live-write-check: DRY RUN: nothing is sent to any station, no binary runs, no credential file is read\n",
		"live-write-check: module: unnamed\n", "live-write-check: station: Lab (not contacted)\n",
		"live-write-check:   folder  /Drivers/Fx  (n4_create_component baja:Folder under /Drivers)\n",
		"live-write-check:   point   /Drivers/Fx/a  control:NumericWritable\n", "live-write-check:   set     a.s = 1 (baja:Double)\n",
		"live-write-check:     /Drivers/Fx/a.out -> /Facade/X.in\n",
		"live-write-check: write scope: station:|slot:/Drivers/Fx station:|slot:/Facade/X\n",
		"live-write-check:   check   c: GET /p expect 200\n", "  {\"tool\":\"n4_connect\"",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the plan lacks %q:\n%s", want, out.String())
		}
	}
	if errb.Len() != 0 {
		t.Errorf("stderr: %q", errb.String())
	}
}
