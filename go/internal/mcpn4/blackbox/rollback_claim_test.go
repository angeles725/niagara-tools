package blackbox

// Two servers on one state dir never both roll back a batch (#1785).

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

// heldRollback starts the rollback of a removal on one server and holds it at its first station
// read, after its journal checks; a second server on the same state dir has its own dry run.
type heldRollback struct {
	r       *Rig
	other   *Server
	batch   string
	execute Args // the second server's execution
	resume  chan struct{}
	first   chan string // the first server's reply
}

func holdARollback(t *testing.T) heldRollback {
	t.Helper()
	// the rollback of a removal re-adds the component: no value of its own is re-read before the send
	r := verifiedRig(t)
	r.Add("3", "Gone", "baja:Folder")
	batch := r.Srv.RunWrite("n4_remove_component", Args{"parent_ord": Folder, "name": "Gone"})["batch_id"].(string)
	other := Start(t, r.Opts)
	other.OK("n4_connect", Args{"station": StationName, "expected_station": StationName})
	args := Args{"batch_id": batch}
	tok, otherTok := r.Srv.Dry("n4_rollback", args)["confirmation_token"], other.Dry("n4_rollback", args)["confirmation_token"]

	held, resume := make(chan struct{}), make(chan struct{})
	var once sync.Once
	r.Station.SetHook(func(map[string]any) (int, []byte) {
		first := false
		once.Do(func() { first = true })
		if first {
			close(held)
			<-resume
		}
		return 0, nil
	})
	done := make(chan string, 1)
	go func() {
		line, _, err := r.Srv.Exchange(RPC("tools/call", Args{"name": "n4_rollback",
			"arguments": Execute(args, tok)}, 1))
		if err != nil {
			line = err.Error()
		}
		done <- line
	}()
	<-held
	return heldRollback{r, other, batch, Execute(args, otherTok), resume, done}
}

func TestASecondServerCannotRollBackABatchWhileAnotherIs(t *testing.T) {
	t.Parallel()
	h := holdARollback(t)
	r, other, batch := h.r, h.other, h.batch
	second := other.Call("n4_rollback", h.execute)
	close(h.resume)
	first := <-h.first

	if !strings.Contains(first, `"verdict": "verified"`) {
		t.Errorf("the first rollback = %s", first)
	}
	if !second.IsError || !strings.Contains(second.Text, "a rollback of batch "+batch+" is already running (claimed by pid ") {
		t.Errorf("the second rollback was not refused for the claim: %s", second.Text)
	}
	intents := 0
	for _, line := range r.Lines("journal.jsonl") {
		if line["phase"] == "intent" && line["rollback_of"] == batch {
			intents++
		}
	}
	if intents != 1 {
		t.Errorf("%d rollbacks of the batch were sent", intents)
	}
	// once the claim is free, the journal says the batch was rolled back
	if text := other.Err("n4_rollback", h.execute); !strings.Contains(text, "was already rolled back by") {
		t.Errorf("after the first ended: %s", text)
	}
}

func TestARollbackClaimOfAKilledServerNoLongerBlocks(t *testing.T) {
	t.Parallel()
	h := holdARollback(t)
	proc := h.r.Srv.Proc()
	claimedBy := "claimed by pid " + strconv.Itoa(proc.cmd.Process.Pid) + ", "
	if refused := h.other.Err("n4_rollback", h.execute); !strings.Contains(refused, claimedBy) {
		t.Fatalf("while the owner lives: %s, want %q", refused, claimedBy)
	}
	proc.Kill() // it releases nothing itself
	close(h.resume)
	<-h.first
	h.other.OK("n4_rollback", h.execute)
}
