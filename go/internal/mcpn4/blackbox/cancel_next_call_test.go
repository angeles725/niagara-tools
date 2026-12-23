package blackbox

// A cancelled call leaves the server able to call the station again: the next read and the next
// write work while the station still has not answered the cancelled request (#1787).

import "testing"

func TestAReadIsServedAfterARunningReadWasCancelled(t *testing.T) {
	t.Parallel()
	r, _, ord := calcRig(t)
	reached, _, seen := hold(t, r, "loadSlots", 1)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_navigate", Args{"ord": ord}, 1001))
	await(t, reached)
	send(t, p, cancelled(1001))
	if got := r.Srv.OK("n4_navigate", Args{"ord": ord}); len(got) == 0 {
		t.Errorf("the next read answered nothing")
	}
	if n := seen(); n < 2 {
		t.Errorf("%d loadSlots calls, want the next read to reach the station", n)
	}
}

func TestAReadAndAWriteAreServedAfterARunningWriteWasCancelled(t *testing.T) {
	t.Parallel()
	r, _, _ := batchRig(t)
	args := Args{"writes": threeWrites()}
	tok := r.Srv.Dry("n4_set_slot", args)["confirmation_token"]
	reached, _, seen := hold(t, r, "syncTo", 2)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_set_slot", Execute(args, tok), 1001))
	await(t, reached)
	send(t, p, cancelled(1001))
	rows := objects(r.Srv.OK("n4_list_batches", Args{})["batches"])
	if len(rows) != 1 || rows[0]["state"] != "in-doubt" {
		t.Fatalf("batches %v, want the cancelled one in doubt", rows)
	}
	one := Args{"ord": Folder + "/A", "slot": "d", "value": 9.5, "value_type": "baja:Double"}
	if out := r.Srv.RunWrite("n4_set_slot", one); out["verdict"] != "verified" {
		t.Errorf("the next write: %v", out)
	}
	if got := r.Srv.OK("n4_navigate", Args{"ord": Folder + "/A"}); len(got) == 0 {
		t.Errorf("the next read answered nothing")
	}
	if n := seen(); n != 3 {
		t.Errorf("%d sync ops reached the station, want 3: two of the cancelled batch, one of the next write", n)
	}
}
