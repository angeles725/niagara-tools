package blackbox

// A journal that ends in a partial line, after a crash or a full disk (#1781).

import (
	"strings"
	"testing"
)

func TestAWriteAfterATornJournalLineIsListedAndRolledBack(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	nn, h := d.addOut("Calc", "", num(1.0))
	d.Srv.RunWrite("n4_create_component", createArgs("Before"))
	d.appendJournal([]byte(`{"batch_id": "dead`))
	out := d.Srv.RunWrite("n4_set_slot", setOut(nn))
	list := d.Srv.OK("n4_list_batches", Args{})
	if list["total"] != 2.0 || d.batch(out["batch_id"]) == nil {
		t.Fatalf("list = %v", list)
	}
	if text, _ := list["incomplete"].(string); !strings.Contains(text, "1 journal line(s) are unreadable") {
		t.Errorf("incomplete = %q", text)
	}
	if back := d.rollback(out["batch_id"]); back["verdict"] != "verified" {
		t.Errorf("back = %v", back)
	}
	if v := d.value(h, "out", "value"); v != "1.0" {
		t.Errorf("out = %v", v)
	}
}
