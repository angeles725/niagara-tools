package blackbox

// What the server keeps or reports of a failure holds no session password, even when a station slot
// holds that text (#1802).

import (
	"strings"
	"testing"
)

// passwordInASlot is a station whose component A has a string slot holding the session password.
func passwordInASlot(t *testing.T) *Rig {
	r := verifiedRig(t)
	a := r.AddWithOut("A", 1.0)
	r.Set(a.Handle, "note", map[string]any{"nm": "p", "t": "baja:String", "v": "was " + Password})
	return r
}

// noPassword fails for every record of the state file name that holds the session password.
func noPassword(t *testing.T, r *Rig, name string) {
	t.Helper()
	for _, line := range r.Lines(name) {
		if text := jsonText(line); strings.Contains(text, Password) {
			t.Errorf("%s holds the password: %s", name, text)
		}
	}
}

func TestTheJournaledInverseIsScrubbedOfTheSessionPassword(t *testing.T) {
	t.Parallel()
	r := passwordInASlot(t)
	args := Args{"ord": Folder + "/A", "slot": "note", "value": "new", "value_type": "baja:String"}
	token := r.Srv.Dry("n4_set_slot", args)["confirmation_token"]
	r.Srv.OK("n4_set_slot", Execute(args, token))
	results := 0
	for _, line := range r.Lines("journal.jsonl") {
		if line["phase"] != "result" {
			continue
		}
		results++
		if text := jsonText(line["inverse"]); !strings.Contains(text, "was ***") || strings.Contains(text, Password) {
			t.Errorf("journaled inverse = %s", text)
		}
	}
	if results != 1 {
		t.Errorf("%d result record(s), want 1", results)
	}
	noPassword(t, r, "journal.jsonl") // the intent record too
	noPassword(t, r, "audit.jsonl")
}

func TestAHalfSentBatchKeepsAndReportsNoSessionPassword(t *testing.T) {
	t.Parallel()
	r := passwordInASlot(t)
	write := func(slot string, value any, typ string) map[string]any {
		return map[string]any{"ord": Folder + "/A", "slot": slot, "value": value, "value_type": typ}
	}
	args := Args{"writes": []any{write("note", "new", "baja:String"), write("out", 2.0, "baja:StatusNumeric")}}
	text := stopped(t, r, "n4_set_slot", args, 2)
	if !strings.Contains(text, sentMarker) || !strings.Contains(text, "was ***") || strings.Contains(text, Password) {
		t.Errorf("error = %s", text)
	}
	noPassword(t, r, "journal.jsonl")
	noPassword(t, r, "audit.jsonl")
	if list := jsonText(r.Srv.OK("n4_list_batches", Args{})); !strings.Contains(list, "was ***") || strings.Contains(list, Password) {
		t.Errorf("list = %s", list)
	}
}
