package journal_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/journal"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// A rollback that was never sent, or that the station refused whole, rolled nothing back.
func TestTheListNamesOnlyRollbacksThatWereApplied(t *testing.T) {
	const first = "0123456789abcdef0123456789abcdef"
	for _, flag := range []string{`"refused":true,"not_sent":true`, `"refused":true`} {
		dir := t.TempDir()
		second := strings.Repeat("b", 32)
		text := `{"batch_id":"` + first + `","phase":"intent","tool":"n4_set_slot","ts":"1"}` + "\n" +
			`{"batch_id":"` + first + `","phase":"result","ts":"2"}` + "\n" +
			`{"batch_id":"` + second + `","phase":"intent","tool":"n4_rollback","rollback_of":"` + first + `","ts":"3"}` + "\n" +
			`{"batch_id":"` + second + `","phase":"result","ts":"4",` + flag + `}` + "\n"
		if err := os.WriteFile(filepath.Join(dir, "journal.jsonl"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		views, _, err := journal.New(dir).Scan()
		if err != nil {
			t.Fatal(err)
		}
		rows, err := journal.Batches(views)
		if err != nil || len(rows) != 2 {
			t.Fatalf("%d rows, %v", len(rows), err)
		}
		by, _ := rows[1].(*pyjson.Object).Get("rolled_back_by")
		if ids, _ := by.([]any); len(ids) != 0 {
			t.Errorf("%s: rolled back by %v", flag, ids)
		}
	}
}

// Without its result line a batch is in doubt, so removing that line cannot free its rollback.
func TestTheAdviceForACutResultDoesNotSayToRemoveIt(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	dir := t.TempDir()
	text := `{"batch_id":"` + id + `","phase":"intent","tool":"n4_set_slot","ts":"1"}` + "\n" +
		`{"batch_id":"` + id + `","phase":"result","ts":"2","inve`
	if err := os.WriteFile(filepath.Join(dir, "journal.jsonl"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := journal.New(dir).RollbackTarget(id)
	if err == nil || strings.Contains(err.Error(), "run n4_rollback again") || !strings.Contains(err.Error(), "undo it by hand") {
		t.Errorf("advice: %v", err)
	}
}
