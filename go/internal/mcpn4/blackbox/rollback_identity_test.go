package blackbox

// Issue #1818: a rollback acts on the thing the batch made, never on whatever has its name now,
// and a removal's rollback brings slot flags back.

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func (d *dRig) mustSync(op map[string]any) {
	d.T.Helper()
	if _, err := d.sync(op); err != nil {
		d.T.Fatal(err)
	}
}

// drop removes the child name of the component with handle h, by hand.
func (d *dRig) drop(h, name string) { d.mustSync(map[string]any{"nm": "v", "h": h, "n": name}) }

// keeps checks that the node at path is still the one with handle h.
func (d *dRig) keeps(h string, path ...string) {
	d.T.Helper()
	if n := d.node(path...); n == nil || n.Handle != h {
		d.T.Errorf("%v = %+v, want the component with handle %s untouched", path, n, h)
	}
}

func rename(from, to string) Args {
	return Args{"items": []any{map[string]any{"parent_ord": Folder, "name": from, "new_name": to}}}
}

func TestARollbackOfACreateRefusesAReplacedComponent(t *testing.T) {
	t.Parallel()
	for how, replace := range map[string]func(d *dRig){
		"by tool": func(d *dRig) {
			d.Srv.RunWrite("n4_remove_component", removeArgs("Pump"))
			d.Srv.RunWrite("n4_create_component", createArgs("Pump"))
		},
		"by hand": func(d *dRig) { d.drop("3", "Pump"); d.Add("3", "Pump", "kitControl:NumericConst") },
	} {
		t.Run(how, func(t *testing.T) {
			d := destructiveRig(t, nil)
			made := d.Srv.RunWrite("n4_create_component", createArgs("Pump"))
			replace(d)
			h := d.node("Pump").Handle
			wantAll(t, d.refusedRollback(made["batch_id"]), Folder+"/Pump", "nothing")
			d.keeps(h, "Pump")
		})
	}
}

func TestARollbackOfACreateRefusesAGoneComponent(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	made := d.Srv.RunWrite("n4_create_component", createArgs("Pump"))
	d.drop("3", "Pump")
	wantAll(t, d.refusedRollback(made["batch_id"]), Folder+"/Pump", "gone", "nothing")
}

// A handle survives a rename, so undoing a rename and then the create still works.
func TestARollbackFollowsItsComponentThroughARename(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	made := d.Srv.RunWrite("n4_create_component", createArgs("Pump"))
	h := d.node("Pump").Handle
	renamed := d.Srv.RunWrite("n4_rename_component", rename("Pump", "Pump2"))
	d.keeps(h, "Pump2")
	for _, id := range []any{renamed["batch_id"], made["batch_id"]} {
		if out := d.rollback(id); out["verdict"] != "verified" {
			t.Errorf("rollback = %v", out)
		}
	}
	if d.node("Pump") != nil || d.node("Pump2") != nil {
		t.Errorf("children = %v", d.children())
	}
}

func TestARollbackOfARenameRefusesAnUnrelatedComponent(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	d.Add("3", "Pump", "kitControl:NumericConst")
	renamed := d.Srv.RunWrite("n4_rename_component", rename("Pump", "Pump2"))
	d.drop("3", "Pump2")
	h := d.Add("3", "Pump2", "kitControl:NumericConst").Handle
	wantAll(t, d.refusedRollback(renamed["batch_id"]), Folder+"/Pump2", "n4_rename_component", "nothing")
	d.keeps(h, "Pump2")
}

// A chain of renames in one batch is compared name by name as the inverse would walk it.
func TestARollbackOfChainedRenamesStillRuns(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	a := d.Add("3", "A", "kitControl:NumericConst").Handle
	b := d.Add("3", "B", "kitControl:NumericConst").Handle
	items := rename("A", "T")["items"].([]any)
	items = append(items, rename("B", "A")["items"].([]any)...)
	items = append(items, rename("T", "B")["items"].([]any)...)
	swapped := d.Srv.RunWrite("n4_rename_component", Args{"items": items})
	d.keeps(a, "B")
	d.rollback(swapped["batch_id"]) // its read-back cannot tell a swapped name from a kept one
	d.keeps(a, "A")
	d.keeps(b, "B")
}

func TestARollbackOfALinkRefusesAnotherLinkOfItsName(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	_, src := d.addOut("Src", "", num(1.0))
	_, other := d.addOut("Other", "", num(2.0))
	_, tgt := d.addOut("Tgt", "", nil)
	linked := d.Srv.RunWrite("n4_create_link", Args{"source_ord": Folder + "/Src", "source_slot": "out",
		"target_ord": Folder + "/Tgt", "target_slot": "in10"})
	d.drop(tgt, "Link")
	if name, err := d.Station.Link(other, "out", tgt, "in10"); err != nil || name != "Link" {
		t.Fatalf("Link = %q, %v (was %s)", name, err, src)
	}
	wantAll(t, d.refusedRollback(linked["batch_id"]), Folder+"/Tgt/Link", "nothing")
	if d.node("Tgt", "Link") == nil {
		t.Errorf("the unrelated link was removed")
	}
	d.Srv.RunWrite("n4_remove_component", Args{"parent_ord": Folder + "/Tgt", "name": "Link"}) // as the refusal says
	if d.node("Tgt", "Link") != nil {
		t.Errorf("the named tool does not remove a link")
	}
}

// A tag has no handle: its type tells it apart, not the value somebody may have edited since.
func TestARollbackOfATagComparesItsTypeNotItsValue(t *testing.T) {
	t.Parallel()
	for how, c := range map[string]struct {
		typ, value string
		refused    bool
	}{"another type": {"baja:Double", "1.0", true}, "edited": {"baja:String", "edited", false}} {
		t.Run(how, func(t *testing.T) {
			d, pt := tagRig(t)
			tagged := d.Srv.RunWrite("n4_set_tags", Args{"ords": []any{Folder + "/Pt"},
				"add": []any{map[string]any{"id": "tst:label", "value": "made"}}})
			d.drop(pt.Handle, "tst$3alabel")
			d.Set(pt.Handle, "tst$3alabel", map[string]any{"t": c.typ, "v": c.value})
			if c.refused {
				wantAll(t, d.refusedRollback(tagged["batch_id"]), Folder+"/Pt/tst$3alabel", "n4_set_tags", "nothing")
			} else if out := d.rollback(tagged["batch_id"]); out["verdict"] != "verified" {
				t.Errorf("rollback = %v", out)
			}
			if there := d.node("Pt", "tst$3alabel") != nil; there != c.refused {
				t.Errorf("tag present = %v", there)
			}
		})
	}
}

// A removal's rollback gives the component a new handle, so undoing its creation is refused: the
// refusal names the other way.
func TestARollbackOfACreateAfterAnUndoneRemovalNamesTheWayOut(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	made := d.Srv.RunWrite("n4_create_component", createArgs("Pump"))
	removed := d.Srv.RunWrite("n4_remove_component", removeArgs("Pump"))
	d.rollback(removed["batch_id"])
	h := d.node("Pump").Handle
	wantAll(t, d.refusedRollback(made["batch_id"]), Folder+"/Pump", "n4_remove_component", "nothing was changed")
	d.keeps(h, "Pump")
}

// The write whose own read of what it made fails says that its rollback cannot check it.
func TestAWriteWhoseIdentityCannotBeReadSaysSo(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	args := createArgs("Pump")
	dry := d.Srv.Dry("n4_create_component", args)
	added, loads := false, 0
	d.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, sck string, arg map[string]any) error {
		if sck == "syncTo" {
			added = true
		} else if added && sck == "loadSlots" && arg["o"] == Folder {
			if loads++; loads == 2 {
				return errors.New("IOException: identity load refused")
			}
		}
		return nil
	}})
	out := d.Srv.OK("n4_create_component", Execute(args, dry["confirmation_token"]))
	if got := jsonText(out["warnings"]); !strings.Contains(got, "by name") {
		t.Errorf("warnings = %s", got)
	}
}

func rvRollback(t *testing.T, r *Rig, id any) {
	t.Helper()
	args := Args{"batch_id": id}
	dry := r.Srv.Call("n4_rollback", args)
	if dry.IsError {
		t.Fatalf("legitimate rollback refused: %s", dry.Text)
	}
	done := r.Srv.Call("n4_rollback", Execute(args, dry.Structured["confirmation_token"]))
	if done.IsError || done.Structured["verdict"] != "verified" {
		t.Fatalf("rollback: %s %v", done.Text, done.Structured["verdict"])
	}
}

func TestUndoRenameOfAPropertyWhoseValueWasEdited(t *testing.T) {
	d := destructiveRig(t, nil)
	pt := d.Add("3", "Pt", "control:NumericWritable")
	if _, err := d.Station.AddSlot(pt.Handle, "note", map[string]any{"nm": "p", "t": "baja:String", "v": "v1"}, ""); err != nil {
		t.Fatal(err)
	}
	a := d.Srv.RunWrite("n4_rename_component", Args{"items": []any{map[string]any{"parent_ord": Folder + "/Pt",
		"name": "note", "new_name": "memo"}}})
	d.Set(pt.Handle, "memo", map[string]any{"nm": "p", "t": "baja:String", "v": "v2"})
	rvRollback(t, d.Rig, a["batch_id"])
}

func TestUndoCreateOfAStringSlotWhoseValueWasEdited(t *testing.T) {
	d := destructiveRig(t, nil)
	a := d.Srv.RunWrite("n4_create_component", Args{"parent_ord": Folder, "name": "Label", "type": "baja:String"})
	d.Set("3", "Label", map[string]any{"nm": "p", "t": "baja:String", "v": "x"})
	rvRollback(t, d.Rig, a["batch_id"])
}

var identitiesField = regexp.MustCompile(`,\s*"identities":\s*\[[^\[\]]*\]`)

// sealField is the line checksum, which no earlier version wrote.
var sealField = regexp.MustCompile(`, "crc": "[0-9a-f]{8}"`)

// A journal line of the version that recorded no identity rolls back as before and says so.
func TestARollbackOfAnOldJournalLineSaysIdentityWasNotRecorded(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	made := d.Srv.RunWrite("n4_create_component", createArgs("Pump"))
	path := filepath.Join(d.StateDir, "journal.jsonl")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !identitiesField.Match(raw) {
		t.Fatalf("the journal records no identity: %s", raw)
	}
	if err := os.WriteFile(path, sealField.ReplaceAll(identitiesField.ReplaceAll(raw, nil), nil), 0o600); err != nil {
		t.Fatal(err)
	}
	args := Args{"batch_id": made["batch_id"]}
	dry := d.Srv.Dry("n4_rollback", args)
	if got := jsonText(dry["identity_not_recorded"]); !strings.Contains(got, Folder+"/Pump") {
		t.Errorf("dry identity_not_recorded = %s", got)
	}
	out := d.Srv.OK("n4_rollback", Execute(args, dry["confirmation_token"]))
	if got := jsonText(out["identity_not_recorded"]); !strings.Contains(got, Folder+"/Pump") {
		t.Errorf("identity_not_recorded = %s in %v", got, out)
	}
	if out["verdict"] != "verified" || d.node("Pump") != nil {
		t.Errorf("out = %v", out)
	}
}

// flagged is a removed Pump holding a flag on itself, a plain slot, a nested component and
// that component's slot.
func flagged(d *dRig) (pump string) {
	d.T.Helper()
	pump = d.Add("3", "Pump", "kitControl:NumericConst").Handle
	d.Set(pump, "note", map[string]any{"t": "baja:String", "v": "n"})
	sub := d.Add(pump, "Sub", "baja:Folder").Handle
	d.Set(sub, "label", map[string]any{"t": "baja:String", "v": "l"})
	for _, f := range [][3]string{{"3", "Pump", "h"}, {pump, "note", "h"}, {pump, "Sub", "o"}, {sub, "label", "h"}} {
		d.mustSync(map[string]any{"nm": "f", "h": f[0], "n": f[1], "f": f[2]})
	}
	return pump
}

// flagOps counts the set-flags ops the station is asked to apply from now on.
func flagOps(d *dRig) *int {
	n := new(int)
	d.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, sck string, arg map[string]any) error {
		if ops, _ := arg["ops"].([]any); sck == "syncTo" && len(ops) > 0 {
			if op, _ := ops[0].(map[string]any); op["nm"] == "f" {
				*n++
			}
		}
		return nil
	}})
	return n
}

func lostFlag(path, flags string) any {
	return map[string]any{"path": Folder + "/" + path, "flags": flags}
}

func TestARollbackOfARemovalListsTheSlotFlagsItDoesNotRestore(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	flagged(d)
	removed := d.Srv.RunWrite("n4_remove_component", removeArgs("Pump"))
	sent := flagOps(d)
	out := d.rollback(removed["batch_id"])
	want := []any{lostFlag("Pump", "h"), lostFlag("Pump/note", "h"), lostFlag("Pump/Sub", "o"),
		lostFlag("Pump/Sub/label", "h")}
	if got := out["flags_not_restored"]; !reflect.DeepEqual(got, want) || out["verdict"] != "partial" || *sent != 0 {
		t.Errorf("sent %d set-flags ops, out = %v", *sent, out)
	}
}

// The snapshot leaves a computed output out, so its flags cannot come back.
func TestARollbackOfARemovalListsTheFlagsOfASlotItLeftOut(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	pump := flagged(d)
	d.Set(pump, "out", StatusNumeric(4.5, "0"))
	d.mustSync(map[string]any{"nm": "f", "h": pump, "n": "out", "f": "s"})
	removed := d.Srv.RunWrite("n4_remove_component", removeArgs("Pump"))
	out := d.rollback(removed["batch_id"])
	if got := jsonText(out["flags_not_restored"]); out["verdict"] != "partial" || !strings.Contains(got, "Pump/out") {
		t.Errorf("out = %v", out)
	}
}

// A default flag comes back with the re-add (here the type gives its frozen child "o"), so it is
// recorded and not listed.
func TestARollbackOfARemovalDoesNotListADefaultFlag(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	point := d.Add("3", "Pt", "control:NumericWritable").Handle
	d.mustSync(map[string]any{"nm": "f", "h": point, "n": "proxyExt", "f": "o"})
	d.afterAdd(func(_ *boxstation.Station, n *boxstation.Node) {
		if ext := n.Child("proxyExt"); ext != nil {
			ext.Flags = "o"
		}
	})
	removed := d.Srv.RunWrite("n4_remove_component", removeArgs("Pt"))
	if got := jsonText(d.Lines("journal.jsonl")[0]["slot_flags"]); !strings.Contains(got, "proxyExt") {
		t.Fatalf("slot_flags = %s", got)
	}
	out := d.rollback(removed["batch_id"])
	if out["flags_not_restored"] != nil || out["verdict"] != "verified" {
		t.Errorf("out = %v", out)
	}
}

// A frozen child comes with its parent's add, which carries no flags for it.
func TestARollbackOfARemovalListsTheFlagsOfAFrozenChild(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	point := d.Add("3", "Pt", "control:NumericWritable").Handle
	d.mustSync(map[string]any{"nm": "f", "h": point, "n": "proxyExt", "f": "o"})
	removed := d.Srv.RunWrite("n4_remove_component", removeArgs("Pt"))
	out := d.rollback(removed["batch_id"])
	want := []any{lostFlag("Pt/proxyExt", "o")}
	if got := out["flags_not_restored"]; !reflect.DeepEqual(got, want) || out["verdict"] != "partial" {
		t.Errorf("out = %v", out)
	}
}

func TestARollbackOfAnInDoubtReplicationRefusesAReplacedCopy(t *testing.T) {
	t.Parallel()
	d, a := replicaRig(t, 200)
	adds := 0
	d.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, sck string, _ map[string]any) error {
		if sck != "syncTo" {
			return nil
		}
		if adds++; adds == 3 { // two copies are in place, the third add fails
			return errors.New("ValueError: refused")
		}
		return nil
	}})
	dry := d.Srv.Dry("n4_replicate_points", replicateArgs())
	d.Srv.Err("n4_replicate_points", Execute(replicateArgs(), dry["confirmation_token"]))
	d.Station.SetFaults(boxstation.Faults{})
	id := d.Lines("journal.jsonl")[0]["batch_id"]
	d.drop(a.Handle, "K1")
	other := d.Add(a.Handle, "K1", "kitControl:NumericConst")
	got := d.Srv.Err("n4_rollback", Args{"batch_id": id})
	if !strings.Contains(got, Folder+"/A/K1") || !strings.Contains(got, "nothing") {
		t.Errorf("refusal = %s", got)
	}
	d.keeps(other.Handle, "A", "K1")
}

// The add of a struct slot carries no flags for its fields.
func TestARollbackOfAStructSlotReportsItsFieldFlags(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	pump := d.Add("3", "Pump", "kitControl:NumericConst").Handle
	d.Set(pump, "sn", StatusNumeric(1, "0"))
	d.Station.Do(func(st *boxstation.Station) { st.ByHandle(pump).Child("sn").Child("value").Flags = "r" })
	args := Args{"parent_ord": Folder + "/Pump", "name": "sn"}
	removed := d.Srv.RunWrite("n4_remove_component", args)
	sent := flagOps(d)
	out := d.rollback(removed["batch_id"])
	if got := jsonText(out["flags_not_restored"]); out["verdict"] != "partial" || !strings.Contains(got, "Pump/sn/value") ||
		*sent != 0 {
		t.Errorf("sent %d set-flags ops, out = %v", *sent, out)
	}
}
