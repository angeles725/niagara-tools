package journal

// The journal after a crash or a full disk (#1781): a torn last line must not swallow the next
// record, an intent is on disk before Append returns, and one call parses the journal once.

import (
	"os"
	"strings"
	"testing"
)

const tornID = "0000000000000000000000000000000d"

func tear(t *testing.T, j *Journal, text string) {
	t.Helper()
	fh, err := os.OpenFile(j.Path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	if _, err := fh.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func completed(t *testing.T, j *Journal, id string) {
	t.Helper()
	appendAll(t, j.File, `{"batch_id": "`+id+`", "phase": "intent", "tool": "t", "station_name": "S"}`,
		`{"batch_id": "`+id+`", "phase": "result", "verdict": "verified", "inverse": [{"nm": "v"}]}`)
}

func TestARecordAfterATornLineIsListedAndCanBeRolledBack(t *testing.T) {
	for _, torn := range []string{`{"batch_id": "dead`, `{`, "\x00\x00\x00"} {
		j := New(stateDir(t))
		completed(t, j, idA)
		tear(t, j, torn)
		completed(t, j, idB)
		views, bad, err := j.Scan()
		if err != nil || len(views) != 2 || len(bad) != 1 || bad[0].Line != 3 || bad[0].Reason != "JSONDecodeError" {
			t.Fatalf("%q: %d views, %+v, %v; want both batches and line 3 unreadable", torn, len(views), bad, err)
		}
		for _, id := range []string{idA, idB} {
			if _, err := j.RollbackTarget(id); err != nil {
				t.Errorf("%q: rollback of %s refused: %v", torn, id, err)
			}
		}
		out, err := j.ListBatches(50)
		if err != nil {
			t.Fatal(err)
		}
		if text := dumps(t, out); !strings.Contains(text, `"total": 2`) ||
			!strings.Contains(text, `"unreadable journal line 3: JSONDecodeError"`) {
			t.Errorf("%q: %s", torn, text)
		}
	}
}

// a torn line that names a batch may be that batch's lost result or rollback
func TestATornLineBlocksTheBatchItNames(t *testing.T) {
	j := New(stateDir(t))
	completed(t, j, idA)
	completed(t, j, idB)
	tear(t, j, `{"batch_id": "`+tornID+`", "phase": "result", "rollback_of": "`+idA+`", "inv`)
	if _, err := j.RollbackTarget(idA); err == nil || !strings.Contains(err.Error(), "line(s) 5 (JSONDecodeError)") {
		t.Errorf("rollback of the named batch = %v", err)
	}
	if _, err := j.RollbackTarget(idB); err != nil {
		t.Errorf("rollback of another batch = %v", err)
	}
}

func TestATornAuditLineDoesNotSwallowTheNextEntry(t *testing.T) {
	a := NewAuditLog(stateDir(t))
	appendAll(t, a.File, `{"tool": "one"}`)
	tear(t, &Journal{File: a.File}, `{"tool": "tw`)
	appendAll(t, a.File, `{"tool": "three"}`)
	entries, bad := a.Scan()
	if len(entries) != 2 || len(bad) != 1 || bad[0].Line != 2 || bad[0].Reason != "JSONDecodeError" {
		t.Fatalf("%d entries, %+v", len(entries), bad)
	}
}

func TestAnIntentIsSyncedBeforeAppendReturns(t *testing.T) {
	var synced []string // the file's content at each sync of the journal
	old := syncFile
	t.Cleanup(func() { syncFile = old })
	j := New(stateDir(t))
	syncFile = func(fh *os.File) error {
		if fh.Name() == j.Path {
			synced = append(synced, fileText(t, j.Path))
		}
		return old(fh)
	}
	for i, phase := range []string{"intent", "component-intent", "relink-intent", "frozen-config-intent"} {
		if err := j.Append(entry(t, `{"batch_id": "b", "phase": "`+phase+`", "ops": []}`)); err != nil {
			t.Fatal(err)
		}
		if len(synced) != i+1 || synced[i] != fileText(t, j.Path) {
			t.Fatalf("%s: %d syncs, want one holding the whole record", phase, len(synced))
		}
	}
	if err := j.Append(entry(t, `{"batch_id": "b", "phase": "result"}`)); err != nil {
		t.Fatal(err)
	}
	if len(synced) != 4 {
		t.Errorf("%d syncs: a lost result only leaves the batch in-doubt, it is not synced", len(synced))
	}
}

func TestAFailedSyncFailsTheAppend(t *testing.T) {
	old := syncFile
	t.Cleanup(func() { syncFile = old })
	syncFile = func(*os.File) error { return os.ErrInvalid }
	if err := New(stateDir(t)).Append(entry(t, `{"batch_id": "b", "phase": "intent"}`)); err == nil {
		t.Error("an intent that may not be on disk was reported as written")
	}
}

// the lookups one n4_rollback makes
func TestTheLookupsOfOneRollbackParseEachLineOnce(t *testing.T) {
	j := New(stateDir(t))
	completed(t, j, idA)
	completed(t, j, idB)
	parsed, old := 0, loads
	t.Cleanup(func() { loads = old })
	loads = func(b []byte) (any, error) { parsed++; return old(b) }
	lookups := func() {
		view, err := j.RollbackTarget(idA)
		if err != nil {
			t.Fatal(err)
		}
		inverse, _ := view.Get("inverse")
		inverse.([]any)[0] = "changed by the caller"
		view.Set("tool", "changed by the caller")
		if err := j.EarlierRollbacks(idA); err != nil {
			t.Fatal(err)
		}
		if _, err := j.Views(); err != nil {
			t.Fatal(err)
		}
	}
	lookups()
	if parsed != 4 {
		t.Errorf("%d line decodes for a 4-line journal, want 4", parsed)
	}
	lookups()
	if got := read(t, j, idA); strings.Contains(got, "changed by the caller") {
		t.Errorf("a caller changed the journal's own view: %s", got)
	}
	completed(t, j, tornID) // appended lines are seen
	if views, _ := j.Views(); len(views) != 3 {
		t.Errorf("%d views after an append, want 3", len(views))
	}
}
