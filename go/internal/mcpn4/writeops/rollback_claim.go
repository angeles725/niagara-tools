package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// batchJournal is what the rollback reads of the journal (journal.Journal).
type batchJournal interface {
	RollbackTarget(batchID any) (*pyjson.Object, error)
	EarlierRollbacks(batchID string) error
}

// claimRollback keeps a second server on the same state dir off the batch while it is rolled back.
func claimRollback(w *plan.State, args *pyjson.Object) (func(), error) {
	j, ok := w.Journal.(interface{ ClaimRollback(any) (func(), error) })
	if !ok {
		return nil, &plan.PyError{Type: "AttributeError", Msg: "the journal cannot claim a rollback"}
	}
	bid, _ := args.Get("batch_id")
	return j.ClaimRollback(bid)
}
