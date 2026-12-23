package blackbox

// n4_no_audit_slots (#1187 part b): the slots flagged no-audit (A) below a base, read-only.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// noAuditRig is a connected rig with three dynamic slots: two flagged A (one among other flags)
// and one that is not.
func noAuditRig(t *testing.T) *Rig {
	r := inventoryRig(t)
	pump := r.Add("3", "Pump", "")
	r.addProp(pump.Handle, "setpoint", "baja:Double", "20.0", "hA")
	r.addProp(pump.Handle, "note", "baja:String", "x", "h")
	valve := r.Add("3", "Valve", "")
	r.addProp(valve.Handle, "mode", "baja:String", "auto", "A")
	return r
}

// flaggedSlots is the reply's slots as "component slot flags source" lines.
func flaggedSlots(t *testing.T, out map[string]any) []string {
	t.Helper()
	var got []string
	for _, e := range listOf(out["slots"]) {
		m := e.(map[string]any)
		got = append(got, strings.Join([]string{asString(m["component"]), asString(m["slot"]), asString(m["flags"]),
			asString(m["flags_source"])}, " "))
	}
	return got
}

func listOf(v any) []any { l, _ := v.([]any); return l }

func asString(v any) string { s, _ := v.(string); return s }

func TestNoAuditSlotsListsTheTwoFlaggedSlotsAndNotTheOtherAndWritesNothing(t *testing.T) {
	t.Parallel()
	r := noAuditRig(t)
	out := r.Srv.OK("n4_no_audit_slots", Args{"base": Folder})
	want := []string{"slot:/Folder/Pump setpoint hA instance", "slot:/Folder/Valve mode A instance"}
	if got := flaggedSlots(t, out); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("slots = %v, want %v", got, want)
	}
	if out["truncated"] != false || asJSONText(t, out["counts"]) !=
		`{"components_scanned":3,"flagged":2,"slots_scanned":5,"unknown_flags":0}` {
		t.Errorf("truncated %v counts %s", out["truncated"], asJSONText(t, out["counts"]))
	}
	how, _ := out["how_read"].(string)
	for _, needle := range []string{"BOX load", "not BQL", "flags the station sends"} {
		if !strings.Contains(how, needle) {
			t.Errorf("how_read lacks %q: %s", needle, how)
		}
	}
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s: %v", key, out)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
}

func TestNoAuditSlotsCapsTheScanAtMaxComponents(t *testing.T) {
	t.Parallel()
	r := noAuditRig(t)
	out := r.Srv.OK("n4_no_audit_slots", Args{"base": Folder, "max_components": 2})
	if out["truncated"] != true || asJSONText(t, out["counts"]) !=
		`{"components_scanned":2,"flagged":1,"slots_scanned":4,"unknown_flags":0}` {
		t.Errorf("truncated %v counts %s", out["truncated"], asJSONText(t, out["counts"]))
	}
}

func TestNoAuditSlotsReadsDeclaredFlagsOfOmittedAndActionSlotsAndInstanceOverride(t *testing.T) {
	t.Parallel()
	r := inventoryRig(t)
	r.Station.SetRegistry(map[string]any{"kitControl:NumericConst": map[string]any{"c": []any{
		map[string]any{"st": "p", "n": "hidden", "f": "A"},  // declared A, not in the load (at default)
		map[string]any{"st": "p", "n": "cleared", "f": "A"}, // declared A, the instance clears it
		map[string]any{"st": "a", "n": "reset", "f": "A"},   // an action: only the contract holds it
		map[string]any{"st": "t", "n": "fired"},             // a topic without flags
		map[string]any{"st": "p", "n": "kept", "f": "h"}}}})
	c := r.Add("3", "Calc", "")
	r.Set(c.Handle, "cleared", map[string]any{"nm": "p", "t": "baja:String", "v": "x"})
	r.Station.Do(func(st *boxstation.Station) { st.ByHandle(c.Handle).Child("cleared").Flags = "h" })
	out := r.Srv.OK("n4_no_audit_slots", Args{"base": Folder})
	want := []string{"slot:/Folder/Calc hidden A contract", "slot:/Folder/Calc reset A contract"}
	if got := flaggedSlots(t, out); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("slots = %v, want %v", got, want)
	}
	kinds := []string{}
	for _, e := range listOf(out["slots"]) {
		kinds = append(kinds, asString(e.(map[string]any)["kind"]))
	}
	if strings.Join(kinds, ",") != "property,action" {
		t.Errorf("kinds = %v", kinds)
	}
}

func TestNoAuditSlotsSaysWhenTheFlagsOfASlotCannotBeDecided(t *testing.T) {
	t.Parallel()
	r := noAuditRig(t)
	r.Station.SetRegistry(map[string]any{"kitControl:NumericConst": nil}) // a type the station cannot describe
	out := r.Srv.OK("n4_no_audit_slots", Args{"base": Folder})
	if got := flaggedSlots(t, out); len(got) != 2 {
		t.Errorf("instance flags are still read: %v", got)
	}
	if unknown, _ := out["counts"].(map[string]any)["unknown_flags"].(float64); unknown == 0 {
		t.Errorf("counts = %s", asJSONText(t, out["counts"]))
	}
	if notes := asJSONText(t, out["notes"]); !strings.Contains(notes, "type contracts") {
		t.Errorf("notes = %s", notes)
	}
}
