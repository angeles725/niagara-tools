package blackbox

// A batch that stops halfway lists the inverse of the ops the station accepted only, and the
// inverse of the op in doubt apart, marked; an op that was never sent is in neither (#1786).

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// failSync makes the station refuse the k-th sync op of the run.
func failSync(r *Rig, k int) {
	ops := 0
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, key string, _ map[string]any) error {
		if key != "syncTo" {
			return nil
		}
		if ops++; ops == k {
			return errors.New("boom")
		}
		return nil
	}})
}

// listAfter decodes the JSON list that follows marker in text; nil when marker is not there.
func listAfter(t *testing.T, text, marker string) []map[string]any {
	t.Helper()
	_, rest, ok := strings.Cut(text, marker)
	if !ok {
		return nil
	}
	var v []any
	if err := json.NewDecoder(strings.NewReader(rest)).Decode(&v); err != nil {
		t.Fatalf("after %q: %v in %s", marker, err, text)
	}
	return objects(v)
}

// slotsOf are the slot names (n) of ops, in order.
func slotsOf(ops []map[string]any) string {
	names := []string{}
	for _, o := range ops {
		n, _ := o["n"].(string)
		names = append(names, n)
	}
	return strings.Join(names, ",")
}

const (
	sentMarker  = "Inverse of the sent ops: "
	doubtSuffix = ", in doubt (apply it only if a read-back shows that op was applied): "
)

// stopped runs tool through its dry run and an execution that fails at sync op k.
func stopped(t *testing.T, r *Rig, tool string, args Args, k int) string {
	t.Helper()
	tok := r.Srv.Dry(tool, args)["confirmation_token"]
	failSync(r, k)
	return r.Srv.Err(tool, Execute(args, tok))
}

func TestAHalfSentSetSlotBatchListsTheSentInverseAndMarksTheOneInDoubt(t *testing.T) {
	t.Parallel()
	r, a, _ := batchRig(t)
	text := stopped(t, r, "n4_set_slot", Args{"writes": threeWrites()}, 2)
	sent := listAfter(t, text, sentMarker)
	if len(sent) != 1 || sent[0]["h"] != a.Handle || sent[0]["n"] != "out" {
		t.Errorf("sent inverse = %v, want op 1 only: %s", sent, text)
	}
	doubt := listAfter(t, text, "Inverse of op 2"+doubtSuffix)
	if len(doubt) != 1 || doubt[0]["h"] != a.Handle || doubt[0]["n"] != "d" {
		t.Errorf("inverse in doubt = %v, want op 2: %s", doubt, text)
	}
	lines := r.Lines("journal.jsonl")
	last := lines[len(lines)-1]
	if kept := objects(last["inverse"]); len(kept) != 1 || kept[0]["n"] != "out" {
		t.Errorf("journaled inverse = %v, want op 1 only", last["inverse"])
	}
	if strings.Count(text, `"nm":"s"`) != 2 {
		t.Errorf("an op that was never sent is listed: %s", text)
	}
}

func TestAFailedFirstOpListsNoSentInverse(t *testing.T) {
	t.Parallel()
	r, a, _ := batchRig(t)
	text := stopped(t, r, "n4_set_slot", Args{"writes": threeWrites()}, 1)
	if !strings.Contains(text, sentMarker+"[]. Inverse of op 1"+doubtSuffix) {
		t.Errorf("want an empty sent inverse and op 1 in doubt: %s", text)
	}
	if doubt := listAfter(t, text, "Inverse of op 1"+doubtSuffix); len(doubt) != 1 || doubt[0]["h"] != a.Handle {
		t.Errorf("inverse in doubt = %v", doubt)
	}
}

// The planned inverse of a rename is in reverse order: the sent one is not its first entry.
func TestAHalfSentRenameListsTheRenameBackOfTheSentItemOnly(t *testing.T) {
	t.Parallel()
	r := verifiedRig(t)
	for _, name := range []string{"P", "Q", "R"} {
		r.Add("3", name, "baja:Folder")
	}
	items := []any{}
	for _, name := range []string{"P", "Q", "R"} {
		items = append(items, map[string]any{"parent_ord": Folder, "name": name, "new_name": name + "2"})
	}
	text := stopped(t, r, "n4_rename_component", Args{"items": items}, 2)
	sent, doubt := listAfter(t, text, sentMarker), listAfter(t, text, "Inverse of op 2"+doubtSuffix)
	if jsonText(sent) == "null" || len(sent) != 1 || !strings.Contains(jsonText(sent), "P2") {
		t.Errorf("sent inverse = %v: %s", sent, text)
	}
	if len(doubt) != 1 || !strings.Contains(jsonText(doubt), "Q2") {
		t.Errorf("inverse in doubt = %v: %s", doubt, text)
	}
	if strings.Contains(jsonText(sent)+jsonText(doubt), "R2") {
		t.Errorf("the item never sent is listed: %s", text)
	}
}

// One remove is undone by several ops (a bare add, then one set per child), and the inverse of an
// added date comes before them.
func TestAHalfSentCalendarChangeListsTheUndoOfTheSentOpsOnly(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	args := setSchedule("Cal", Args{"remove_date": []any{"NewYear"}, "add_date": []any{fridays}})
	text := stopped(t, r, "n4_set_schedule", args, 2)
	sent, doubt := listAfter(t, text, sentMarker), listAfter(t, text, "Inverse of op 2"+doubtSuffix)
	if len(sent) == 0 || sent[0]["nm"] != "a" || sent[0]["n"] != "NewYear" || strings.Contains(slotsOf(sent), "Fridays") {
		t.Errorf("sent inverse = %v, want the re-add of the removed date only: %s", sent, text)
	}
	if len(doubt) != 1 || doubt[0]["nm"] != "v" || doubt[0]["n"] != "Fridays" {
		t.Errorf("inverse in doubt = %v: %s", doubt, text)
	}
}

func TestAHalfSentSpyderProgramListsTheNamesItChangedOnly(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	text := stopped(t, p.Rig, programTool, progArgs, 2)
	sent, doubt := listAfter(t, text, sentMarker), listAfter(t, text, "Inverse of op 2"+doubtSuffix)
	if len(sent) != 1 || !strings.Contains(jsonText(sent), `"v":"COMP1_A"`) {
		t.Errorf("sent inverse = %v: %s", sent, text)
	}
	if len(doubt) != 1 || !strings.Contains(jsonText(doubt), `"v":"RA_T"`) {
		t.Errorf("inverse in doubt = %v: %s", doubt, text)
	}
}

func TestAHalfSentTagBatchListsTheUndoOfTheSentOpsOnly(t *testing.T) {
	t.Parallel()
	d, _ := tagRig(t)
	d.Add("3", "Pt2", "control:NumericWritable")
	args := Args{"ords": []any{Folder + "/Pt", Folder + "/Pt2"}, "add": []any{map[string]any{"id": "tst:box"}}}
	text := stopped(t, d.Rig, "n4_set_tags", args, 2)
	if sent := listAfter(t, text, sentMarker); len(sent) != 1 {
		t.Errorf("sent inverse = %v, want one op: %s", sent, text)
	}
	if !strings.Contains(text, "Op 2, in doubt, has no inverse listed here: inspect the station") {
		t.Errorf("op 2 is not marked: %s", text)
	}
}
