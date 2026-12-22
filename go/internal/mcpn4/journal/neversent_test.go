package journal

// A batch the server never sent does not hold up a rollback; any doubt still does (#1787).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// cutRollback is the intent line of a rollback of idA, cut after rollback_of.
const cutRollback = `{"batch_id": "` + tornID + `", "ts": "T", "tool": "n4_rollback", "ops": [{"nm": "s"}], ` +
	`"inverse_plan": [], "station_name": "S", "phase": "intent", "targets": {}, "rollback_of": "` + idA + `", "reli`

func TestACutRollbackIntentThatWasNeverSentDoesNotBlockTheFirstBatch(t *testing.T) {
	j := New(stateDir(t))
	completed(t, j, idA)
	tear(t, j, cutRollback)
	for range 2 { // still the last line, then closed by the next record
		if _, err := j.RollbackTarget(idA); err != nil {
			t.Errorf("rollback of the first batch = %v", err)
		}
		completed(t, j, idB)
	}
	if _, bad, _ := j.Scan(); len(bad) != 1 {
		t.Errorf("the cut line is no longer listed: %+v", bad)
	}
}

func TestACutLineThatDoesNotProveNothingWasSentStillBlocks(t *testing.T) {
	head := `{"batch_id": "` + tornID + `", "ts": "T", `
	of := `"rollback_of": "` + idA + `"`
	for name, lines := range map[string]string{
		"a cut result line":          head + `"phase": "result", "accepted": [], ` + of + `, "inv`,
		"no phase":                   head + of + `, "tar`,
		"a phase inside a value":     head + `"ops": [{"phase": "intent"}], ` + of + `, "tar`,
		"zero bytes of a crash":      cutRollback + "\x00\x00\x00",
		"a record glued to it":       cutRollback + `{"batch_id": "` + idB + `", "phase": "result"}`,
		"its batch has a result":     cutRollback + "\n" + head + `"phase": "result", "verdict": "verified"}`,
		"its batch has a later op":   cutRollback + "\n" + head + `"phase": "relink-intent", "ops": []}`,
		"its batch has a cut result": cutRollback + "\n" + head + `"phase": "resu`,
		"no batch id of its own":     `{"phase": "intent", ` + of + `, "tar`,
	} {
		j := New(stateDir(t))
		completed(t, j, idA)
		tear(t, j, lines)
		_, err := j.RollbackTarget(idA)
		if err == nil || !strings.Contains(err.Error(), "line(s) 3 (JSONDecodeError)") {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, want := range []string{"cannot show whether", "read on the station", "batch " + idA + " are all still in place",
			"keep a copy"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal does not say %q: %v", name, want, err)
			}
		}
	}
}

func TestANotSentRecordProvesACutIntentWentNowhere(t *testing.T) {
	j := New(stateDir(t))
	completed(t, j, idA)
	tear(t, j, cutRollback)
	appendAll(t, j.File, `{"batch_id": "`+tornID+`", "phase": "result", "verdict": "not_sent", "refused": true, "not_sent": true}`)
	if _, err := j.RollbackTarget(idA); err != nil {
		t.Errorf("rollback of the first batch = %v", err)
	}
}

func TestANotSentBatchIsNeitherInDoubtNorARollback(t *testing.T) {
	j := New(stateDir(t))
	completed(t, j, idA)
	appendAll(t, j.File, `{"batch_id": "`+idB+`", "phase": "intent", "tool": "n4_rollback", "rollback_of": "`+idA+`"}`,
		`{"batch_id": "`+idB+`", "phase": "result", "verdict": "not_sent", "inverse": [], "refused": true, "not_sent": true}`)
	if got := read(t, j, idB); !strings.Contains(got, `"state": "not-sent"`) {
		t.Errorf("view = %s", got)
	}
	if err := j.EarlierRollbacks(idA); err != nil {
		t.Errorf("earlier rollbacks = %v", err)
	}
	if _, err := j.RollbackTarget(idB); err == nil || !strings.Contains(err.Error(), "was never sent") {
		t.Errorf("rollback of it = %v", err)
	}
}

// The listing is where a person looks after a cancelled write, which got no reply.
func TestTheListShowsHowToUndoABatchThatStoppedHalfway(t *testing.T) {
	j := New(stateDir(t))
	completed(t, j, idA)
	appendAll(t, j.File, `{"batch_id": "`+idB+`", "phase": "intent", "tool": "t", "inverse_plan": [1, 2, 3]}`,
		`{"batch_id": "`+idB+`", "phase": "result", "inverse": [1], "in_doubt": true, "sent": 1, "failed_op": 1}`)
	appendAll(t, j.File, `{"batch_id": "`+tornID+`", "phase": "intent", "tool": "t", "inverse_plan": [4]}`)
	out, err := j.ListBatches(50)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := out.Get("batches")
	want := []string{"", `"sent": 1, "inverse": [1], "inverse_plan": [1, 2, 3]`, ""}
	base := "batch_id,tool,station_name,ts,result_ts,state,verdict,rollback_of,rolled_back_by"
	for i, w := range want {
		row := dumps(t, rows.([]any)[i])
		keys := strings.Join(keysOf(rows.([]any)[i]), ",")
		if w == "" && keys != base {
			t.Errorf("row %d keys = %s", i, keys)
		}
		if w != "" && !strings.Contains(row, w) {
			t.Errorf("row %d = %s, want %s", i, row, w)
		}
	}
}

func keysOf(row any) []string { return row.(*pyjson.Object).Keys() }
