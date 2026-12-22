package blackbox

// A cancelled write gets no reply, so the list of batches is where the person finds what undoes it,
// the op in doubt too (#1787).

import "testing"

func TestACancelledWriteIsListedWithTheInverseOfTheOpInDoubt(t *testing.T) {
	t.Parallel()
	r, a, _ := batchRig(t)
	args := Args{"writes": threeWrites()}
	tok := r.Srv.Dry("n4_set_slot", args)["confirmation_token"]
	reached, _, _ := hold(t, r, "syncTo", 2)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_set_slot", Execute(args, tok), 1))
	await(t, reached)
	send(t, p, cancelled(1), RPC("blackbox/sync", nil, 2))
	nextLine(t, p)
	row := objects(r.Srv.OK("n4_list_batches", Args{})["batches"])[0]
	sent, planned := objects(row["inverse"]), objects(row["inverse_plan"])
	if row["state"] != "in-doubt" || row["sent"] != 1.0 || len(sent) != 1 || sent[0]["n"] != "out" {
		t.Errorf("row = %v", row)
	}
	if len(planned) != 3 || planned[1]["h"] != a.Handle || planned[1]["n"] != "d" {
		t.Errorf("inverse_plan = %v, want the undo of all three ops, op 2 too", planned)
	}
}
