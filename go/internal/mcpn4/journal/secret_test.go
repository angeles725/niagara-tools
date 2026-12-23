package journal

import (
	"strings"
	"testing"
)

// A journal written by an earlier version may hold a secret (FAKE- is made up).
func TestTheListMasksASecretOfAnOldHalfwayBatch(t *testing.T) {
	j := New(stateDir(t))
	old := `{"nm": "s", "n": "pwd", "b": {"nm": "p", "t": "baja:Password", "v": "FAKE-old"}}`
	appendAll(t, j.File, `{"batch_id": "`+idA+`", "phase": "intent", "tool": "n4_set_slot", "inverse_plan": [`+old+`]}`,
		`{"batch_id": "`+idA+`", "phase": "result", "inverse": [`+old+`], "in_doubt": true, "sent": 1, "failed_op": 1}`)
	out, err := j.ListBatches(50)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := out.Get("batches")
	if row := dumps(t, rows.([]any)[0]); strings.Contains(row, "FAKE-") || !strings.Contains(row, `"v": "***"`) {
		t.Errorf("row = %s", row)
	}
}
