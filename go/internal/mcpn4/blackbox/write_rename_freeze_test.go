package blackbox

// n4_rename_component freeze_history_names (#1296): the frozen literal is the name part of the id
// the extension stored, a disabled extension is deferred, every frozen entry says its pattern is
// lost and the read-back checks the stored id did not move.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const pendingID = "/" + StationName + "/Temp"

// pendingRig is a Folder holding Temp2 (already renamed from Temp, the extension not restarted
// since) with the extension hist: historyName %parent.name%, stored id /<station>/Temp.
func pendingRig(t *testing.T, enabled string) (*historyRig, Component) {
	h := newHistoryRig(t, "Slot Path,Id\nslot:/Folder/Temp2/hist,"+pendingID+"\n")
	pt := h.Add("3", "Temp2", "baja:Folder")
	ext := h.Add(pt.Handle, "hist", "history:NumericIntervalHistoryExt")
	h.Set(ext.Handle, "historyName", map[string]any{"nm": "p", "t": "baja:Format", "v": "%parent.name%"})
	if enabled != "" {
		h.Set(ext.Handle, "enabled", map[string]any{"nm": "p", "t": "baja:Boolean", "v": enabled})
	}
	h.Station.Do(func(st *boxstation.Station) {
		node := st.ByHandle(pt.Handle).Child("hist")
		node.Child("historyConfig").Child("id").Value = pendingID
		if en := node.Child("enabled"); en != nil {
			en.Flags = "s" // a flagged slot is listed even at its default, so the load says "false"
		}
	})
	return h, ext
}

func freezeArgs() Args { return renameArgs("Temp2", "freeze_history_names", true) }

// freezeOf is the history_freeze object of a dry run.
func freezeOf(t *testing.T, dry map[string]any) map[string]any {
	t.Helper()
	f, ok := dry["history_freeze"].(map[string]any)
	if !ok {
		t.Fatalf("no history_freeze in %v", dry)
	}
	return f
}

func TestFreezeWritesTheNameOfTheStoredIdNotThePatternFormattedNow(t *testing.T) {
	t.Parallel()
	h, _ := pendingRig(t, "true")
	dry := h.Srv.Dry("n4_rename_component", freezeArgs())
	ops := objects(planOf(dry)["ops"])
	if len(ops) != 2 || jsonText(ops[0]["b"]) != `{"nm":"p","t":"baja:Format","v":"Temp"}` {
		t.Fatalf("ops %v, want the first to freeze historyName to Temp (not Temp2)", planOf(dry)["ops"])
	}
	inv := objects(planOf(dry)["inverse"])
	if last := inv[len(inv)-1]; jsonText(last["b"]) != `{"nm":"p","t":"baja:Format","v":"%parent.name%"}` {
		t.Errorf("the inverse does not restore the pattern: %v", inv)
	}
	notes, _ := planOf(dry)["notes"].([]any)
	if !strings.Contains(notes[len(notes)-1].(string), "/Folder/Temp2/hist = Temp. ") {
		t.Errorf("notes %q", notes)
	}
}

func TestFreezeSaysEveryFrozenExtensionLosesItsPattern(t *testing.T) {
	t.Parallel()
	h, _ := pendingRig(t, "true")
	dry := h.Srv.Dry("n4_rename_component", freezeArgs())
	f := objects(freezeOf(t, dry)["frozen"])
	if len(f) != 1 || f[0]["ext"] != "/Folder/Temp2/hist" || f[0]["stored_id"] != pendingID ||
		f[0]["historyName"] != "Temp" || f[0]["pattern_lost"] != true || f[0]["old_pattern"] != "%parent.name%" {
		t.Errorf("frozen %v", f)
	}
	done := h.Srv.OK("n4_rename_component", Execute(freezeArgs(), dry["confirmation_token"]))
	req := objects(done["requested"])
	if done["verdict"] != "verified" || len(req) < 2 || req[1]["pattern_lost"] != true || req[1]["old_pattern"] != "%parent.name%" {
		t.Errorf("done %v", done)
	}
}

func TestFreezeDefersADisabledExtensionAndWritesNothingForIt(t *testing.T) {
	t.Parallel()
	h, _ := pendingRig(t, "false")
	dry := h.Srv.Dry("n4_rename_component", freezeArgs())
	ops := objects(planOf(dry)["ops"])
	if len(ops) != 1 || ops[0]["nm"] != "r" {
		t.Errorf("ops %v, want only the rename", planOf(dry)["ops"])
	}
	freeze := freezeOf(t, dry)
	d := objects(freeze["deferred_until_enabled"])
	if len(d) != 1 || d[0]["ext"] != "/Folder/Temp2/hist" || d[0]["stored_id"] != pendingID {
		t.Errorf("deferred_until_enabled %v", d)
	}
	if f, _ := freeze["frozen"].([]any); len(f) != 0 {
		t.Errorf("frozen %v, want none", f)
	}
	notes, _ := planOf(dry)["notes"].([]any)
	if !strings.Contains(jsonText(notes), "deferred_until_enabled") {
		t.Errorf("notes %q", notes)
	}
}

func TestFreezeReadBackIsMismatchWhenTheStoredIdMoved(t *testing.T) {
	t.Parallel()
	h, _ := pendingRig(t, "true")
	h.Station.Do(func(st *boxstation.Station) {
		st.AfterSet = func(st *boxstation.Station, leaf *boxstation.Node) {
			if leaf.Name == "historyName" {
				parentOf(st.Root(), leaf).Child("historyConfig").Child("id").Value = "/" + StationName + "/Temp2"
			}
		}
	})
	dry := h.Srv.Dry("n4_rename_component", freezeArgs())
	done := h.Srv.OK("n4_rename_component", Execute(freezeArgs(), dry["confirmation_token"]))
	obs := objects(done["observed"])
	if done["verdict"] != "mismatch" || !strings.Contains(jsonText(obs), pendingID) ||
		!strings.Contains(jsonText(obs), "/"+StationName+"/Temp2") {
		t.Errorf("done %v", done)
	}
}

func TestFreezeLeavesAnExtensionWhoseHistoryNameIsItsOwnNameAlone(t *testing.T) {
	t.Parallel()
	h := newHistoryRig(t, "Slot Path,Id\nslot:/Folder/NW/hist,/"+StationName+"/hist\n")
	nw := h.Add("3", "NW", "baja:Folder")
	ext := h.Add(nw.Handle, "hist", "history:NumericIntervalHistoryExt")
	h.Set(ext.Handle, "historyName", map[string]any{"nm": "p", "t": "baja:Format", "v": "%name%"})
	dry := h.Srv.Dry("n4_rename_component", renameArgs("NW", "freeze_history_names", true))
	if ops := objects(planOf(dry)["ops"]); len(ops) != 1 || ops[0]["nm"] != "r" {
		t.Errorf("ops %v, want only the rename", planOf(dry)["ops"])
	}
	if _, has := dry["history_freeze"]; has {
		t.Errorf("history_freeze %v, want none", dry["history_freeze"])
	}
}

func TestFreezeRollbackRenamesBackAndRestoresThePattern(t *testing.T) {
	t.Parallel()
	h, _ := pendingRig(t, "true")
	dry := h.Srv.Dry("n4_rename_component", freezeArgs())
	done := h.Srv.OK("n4_rename_component", Execute(freezeArgs(), dry["confirmation_token"]))
	back := h.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	var pattern any
	h.Station.Do(func(st *boxstation.Station) {
		if n := st.ByHandle("3").Child("Temp2"); n != nil {
			pattern = n.Child("hist").Child("historyName").Value
		}
	})
	if pattern != "%parent.name%" {
		t.Errorf("pattern after the rollback %v; reply %v", pattern, back)
	}
}
