package blackbox

// n4_rename_component update_history_ids (#1297, option 2): after the renames, updateHistoryId on
// each enabled extension below the renamed components; the read-back checks the stored id equals
// the resolved one and the record count did not fall.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// updateRig is renameRig whose extension hist is enabled, whose station runs updateHistoryId (the
// stored id becomes /<station>/<parent name>) and whose histories hold the given record counts.
func updateRig(t *testing.T, enabled string, before, after string) *historyRig {
	h := renameRig(t)
	routeOrds(h.sv,
		boxstation.OrdRoute{Needle: "history:HistoryExt", Body: []byte(renameIDsCSV)},
		boxstation.OrdRoute{Needle: "history:/FakeStation/NW|bql:select count(*)", Body: []byte("count(toString)\n" + before + "\n")},
		boxstation.OrdRoute{Needle: "history:/FakeStation/North|bql:select count(*)", Body: []byte("count(toString)\n" + after + "\n")},
		boxstation.OrdRoute{Needle: "niagaraDriver:", Body: []byte(descriptorHead)})
	h.Station.Do(func(st *boxstation.Station) {
		ext := st.ByHandle("3").Child("NW").Child("hist")
		ext.Children = append(ext.Children, &boxstation.Node{Name: "enabled", Type: "baja:Boolean", Value: enabled, Flags: "s"})
		st.Respond = func(st *boxstation.Station, action string, n *boxstation.Node) (any, bool) {
			if action != "updateHistoryId" {
				return nil, false
			}
			n.Child("historyConfig").Child("id").Value = "/" + StationName + "/" + parentOf(st.Root(), n).Name
			return nil, true
		}
	})
	return h
}

func updateArgs() Args { return renameArgs("NW", "update_history_ids", true) }

func TestUpdateHistoryIdsInvokesTheActionAfterTheRenameAndReadsTheIdAndCountBack(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "42", "42")
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	ops := objects(planOf(dry)["ops"])
	if len(ops) != 2 || ops[0]["nm"] != "r" || ops[1]["ssc"] != "invokeAction" ||
		jsonText(ops[1]["arg"]) != `{"a":"updateHistoryId","h":"`+ops[1]["arg"].(map[string]any)["h"].(string)+`"}` {
		t.Fatalf("ops %v", planOf(dry)["ops"])
	}
	inv := objects(planOf(dry)["inverse"])
	if len(inv) != 2 || inv[0]["nm"] != "r" || inv[1]["ssc"] != "invokeAction" {
		t.Errorf("inverse %v, want the rename back then the same action", inv)
	}
	done := h.Srv.OK("n4_rename_component", Execute(updateArgs(), dry["confirmation_token"]))
	if done["verdict"] != "verified" || !strings.Contains(jsonText(done["observed"]), `"stored_id":"/FakeStation/North"`) ||
		!strings.Contains(jsonText(done["observed"]), `"record_count":{"after":42,"before":42}`) {
		t.Errorf("done %v", done)
	}
	var got any
	h.Station.Do(func(st *boxstation.Station) {
		got = st.ByHandle("3").Child("North").Child("hist").Child("historyConfig").Child("id").Value
	})
	if got != "/FakeStation/North" {
		t.Errorf("stored id %v", got)
	}
}

func TestUpdateHistoryIdsIsAMismatchWhenRecordsAreLost(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "42", "0")
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	done := h.Srv.OK("n4_rename_component", Execute(updateArgs(), dry["confirmation_token"]))
	if done["verdict"] != "mismatch" || !strings.Contains(jsonText(done["observed"]), `"record_count":{"after":0,"before":42}`) {
		t.Errorf("done %v", done)
	}
}

func TestUpdateHistoryIdsNamesTheExtensionAndItsFaultWhenTheIdDidNotUpdate(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "42", "42")
	h.Station.Do(func(st *boxstation.Station) {
		st.Respond = func(st *boxstation.Station, action string, n *boxstation.Node) (any, bool) {
			n.Children = append(n.Children, &boxstation.Node{Name: "faultCause", Type: "baja:String", Value: "Duplicate history id"})
			return nil, true // accepted, the id stays
		}
	})
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	done := h.Srv.OK("n4_rename_component", Execute(updateArgs(), dry["confirmation_token"]))
	obs := jsonText(done["observed"])
	if done["verdict"] != "mismatch" || !strings.Contains(obs, "/Folder/North/hist") || !strings.Contains(obs, "Duplicate history id") {
		t.Errorf("done %v", done)
	}
}

func TestUpdateHistoryIdsListsADisabledExtensionAsNotRun(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "false", "42", "42")
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	if ops := objects(planOf(dry)["ops"]); len(ops) != 1 || ops[0]["nm"] != "r" {
		t.Errorf("ops %v, want only the rename", ops)
	}
	if n := noteText(dry); !strings.Contains(n, "update_history_ids did not run on 1 disabled history extension") ||
		!strings.Contains(n, "/Folder/NW/hist") {
		t.Errorf("notes %s", n)
	}
	rep, _ := dry["history_update"].(map[string]any)
	if d := objects(rep["not_run"]); len(d) != 1 || d[0]["ext"] != "/Folder/NW/hist" {
		t.Errorf("history_update %v", dry["history_update"])
	}
}

func TestRenameWithoutUpdateHistoryIdsRunsNoAction(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "42", "42")
	dry := h.Srv.Dry("n4_rename_component", renameArgs("NW"))
	if ops := objects(planOf(dry)["ops"]); len(ops) != 1 || ops[0]["nm"] != "r" {
		t.Errorf("ops %v", ops)
	}
	done := h.Srv.OK("n4_rename_component", Execute(renameArgs("NW"), dry["confirmation_token"]))
	if done["verdict"] != "verified" || len(objects(done["observed"])) != 1 {
		t.Errorf("done %v", done)
	}
}

// n4_rollback replays only the sync ops of an inverse: it renames back and does not run the
// action again, which the plan says.
func TestUpdateHistoryIdsRollbackRenamesBackAndThePlanSaysItDoesNotRunTheAction(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "42", "42")
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	if n := noteText(dry); !strings.Contains(n, "n4_rollback replays only the renames") {
		t.Errorf("notes %s", n)
	}
	done := h.Srv.OK("n4_rename_component", Execute(updateArgs(), dry["confirmation_token"]))
	back := h.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	var named bool
	h.Station.Do(func(st *boxstation.Station) { named = st.ByHandle("3").Child("NW") != nil })
	if !named || back["verdict"] != "verified" {
		t.Errorf("after the rollback: NW present %v; reply %v", named, back)
	}
}

func TestUpdateHistoryIdsNamesTheExtensionWhenTheStationRefusesTheAction(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "42", "42")
	h.Station.Do(func(st *boxstation.Station) { st.Respond = nil })
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	text := h.Srv.Err("n4_rename_component", Execute(updateArgs(), dry["confirmation_token"]))
	if !strings.Contains(text, "updateHistoryId on /Folder/NW/hist") {
		t.Errorf("error %q does not name the extension", text)
	}
}

// An empty history answers select count(*) as its column and no row (measured on 4.15.6.20): 0
// records, not an unreadable count.
func TestUpdateHistoryIdsReadsAZeroRowCountAsZeroRecords(t *testing.T) {
	t.Parallel()
	h := updateRig(t, "true", "", "")
	routeOrds(h.sv,
		boxstation.OrdRoute{Needle: "history:HistoryExt", Body: []byte(renameIDsCSV)},
		boxstation.OrdRoute{Needle: "bql:select count(*)", Body: []byte("count(toString)\n")},
		boxstation.OrdRoute{Needle: "niagaraDriver:", Body: []byte(descriptorHead)})
	dry := h.Srv.Dry("n4_rename_component", updateArgs())
	if n := noteText(dry); strings.Contains(n, "record count") && strings.Contains(n, "could not be read") {
		t.Errorf("notes %s", n)
	}
	done := h.Srv.OK("n4_rename_component", Execute(updateArgs(), dry["confirmation_token"]))
	if done["verdict"] != "verified" || !strings.Contains(jsonText(done["observed"]), `"record_count":{"after":0,"before":0}`) {
		t.Errorf("done %v", done)
	}
}
