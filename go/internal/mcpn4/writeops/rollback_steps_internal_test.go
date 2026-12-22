package writeops

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
)

// A journal that cannot be read back is refused before anything is asked of the station.
func TestARollbackNeedsAJournalItCanRead(t *testing.T) {
	_, err := rollbackPlan(nil, obj("batch_id", "b1"), &plan.State{}, nil)
	if err == nil || plan.PyType(err) != "AttributeError" || plan.PyStr(err) != "the journal cannot be read" {
		t.Fatalf("%v", err)
	}
}

// A recorded set op whose slot is not a string fails the read-back before the station is read.
func TestASetOpWithASlotThatIsNotAStringFailsTheReadBack(t *testing.T) {
	p := &plan.Planned{Data: &rollbackData{ordOf: map[string]string{}}, Ops: []any{obj("nm", "s", "h", "3", "n", true)}}
	_, _, _, verdict, err := rollbackReadback(nil, nil, p, nil, nil)
	if err == nil || verdict != "" || plan.PyType(err) != "AttributeError" ||
		plan.PyStr(err) != "'bool' object has no attribute 'split'" {
		t.Fatalf("%q %v", verdict, err)
	}
}
