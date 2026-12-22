package blackbox

// While a call runs, ping is answered and notifications/cancelled stops the call (#1784).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

// prompt bounds a reply that must not wait for the call in progress.
const prompt = 4 * time.Second

func nextLine(t *testing.T, p *Proc) map[string]any {
	t.Helper()
	select {
	case line := <-p.lines:
		var reply map[string]any
		if err := json.Unmarshal([]byte(line), &reply); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		return reply
	case <-time.After(prompt):
		t.Fatalf("no reply within %s", prompt)
		return nil
	}
}

func send(t *testing.T, p *Proc, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if err := p.Send(line); err != nil {
			t.Fatal(err)
		}
	}
}

func cancelled(id int) string {
	return `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":` + jsonText(id) + `}}`
}

func toolCall(name string, args Args, id int) string {
	return RPC("tools/call", Args{"name": name, "arguments": args}, id)
}

// hold makes the station leave the n-th BOX call of sck unanswered until release (at the latest
// after Timeout); reached is closed when it arrives and seen counts the calls of sck.
func hold(t *testing.T, r *Rig, sck string, n int) (reached chan struct{}, release func(), seen func() int) {
	t.Helper()
	reached = make(chan struct{})
	gate := make(chan struct{})
	var mu sync.Mutex
	count, open := 0, false
	release = func() {
		mu.Lock()
		defer mu.Unlock()
		if !open {
			open = true
			close(gate)
		}
	}
	t.Cleanup(release)
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		msgs, _ := frame["m"].([]any)
		if len(msgs) == 0 {
			return 0, nil
		}
		body, _ := msgs[0].(map[string]any)["b"].(map[string]any)
		if body["sck"] != sck {
			return 0, nil
		}
		mu.Lock()
		count++
		mine := count == n
		mu.Unlock()
		if mine {
			close(reached)
			select {
			case <-gate:
			case <-time.After(Timeout):
			}
		}
		return 0, nil
	})
	return reached, release, func() int { mu.Lock(); defer mu.Unlock(); return count }
}

func await(t *testing.T, reached chan struct{}) {
	t.Helper()
	select {
	case <-reached:
	case <-time.After(Timeout):
		t.Fatal("the call never reached the station")
	}
}

func TestAPingIsAnsweredWhileACallRuns(t *testing.T) {
	t.Parallel()
	r, _, ord := calcRig(t)
	reached, release, _ := hold(t, r, "loadSlots", 1)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_navigate", Args{"ord": ord}, 1))
	await(t, reached)
	send(t, p, cancelled(99), RPC("ping", nil, 2)) // no request 99: ignored
	if got := nextLine(t, p); got["id"] != 2.0 {
		t.Fatalf("first reply %v, want the ping's", got)
	}
	release()
	if got := nextLine(t, p); got["id"] != 1.0 || got["result"] == nil {
		t.Fatalf("call reply %v", got)
	}
}

// stoppedWrite executes a three-write batch whose second op the station never answers, stops it
// with stop and returns the journaled result record without its batch id and time.
func stoppedWrite(t *testing.T, stop func(t *testing.T, p *Proc)) map[string]any {
	t.Helper()
	r, _, _ := batchRig(t)
	args := Args{"writes": threeWrites()}
	tok := r.Srv.Dry("n4_set_slot", args)["confirmation_token"]
	reached, _, seen := hold(t, r, "syncTo", 2)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_set_slot", Execute(args, tok), 1))
	await(t, reached)
	stop(t, p)
	if n := seen(); n != 2 {
		t.Errorf("%d sync ops reached the station, want 2 (none twice, none after the stop)", n)
	}
	lines := r.Lines("journal.jsonl")
	last := lines[len(lines)-1]
	if last["phase"] != "result" || last["in_doubt"] != true {
		t.Fatalf("journal ends with %v, want an in-doubt result", last)
	}
	delete(last, "batch_id")
	delete(last, "ts")
	return last
}

func TestACancelledWriteStopsAndIsJournaledAsAnInterruptedOne(t *testing.T) {
	t.Parallel()
	cancelledRecord := stoppedWrite(t, func(t *testing.T, p *Proc) {
		send(t, p, cancelled(1), RPC("blackbox/sync", nil, 2))
		if got := nextLine(t, p); got["id"] != 2.0 {
			t.Fatalf("reply %v, want only the next request's: the cancelled call gets none", got)
		}
	})
	interruptedRecord := stoppedWrite(t, func(t *testing.T, p *Proc) {
		if err := p.Signal(syscall.SIGINT); err != nil {
			t.Fatal(err)
		}
		p.Wait(t)
	})
	if !reflect.DeepEqual(cancelledRecord["sent"], interruptedRecord["sent"]) ||
		!reflect.DeepEqual(keysOf(cancelledRecord), keysOf(interruptedRecord)) {
		t.Errorf("cancelled %v\ninterrupted %v", cancelledRecord, interruptedRecord)
	}
}

func keysOf(m map[string]any) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func TestACallCancelledWhileQueuedIsNeverRun(t *testing.T) {
	t.Parallel()
	r, _, ord := calcRig(t)
	args := Args{"ord": ord, "slot": "out", "value": 5.5, "value_type": "baja:StatusNumeric"}
	tok := r.Srv.Dry("n4_set_slot", args)["confirmation_token"]
	reached, release, _ := hold(t, r, "loadSlots", 1)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_navigate", Args{"ord": ord}, 1))
	await(t, reached)
	send(t, p, toolCall("n4_set_slot", Execute(args, tok), 2), cancelled(2), RPC("ping", nil, 3))
	nextLine(t, p) // the ping
	release()
	nextLine(t, p) // the navigate
	send(t, p, RPC("blackbox/sync", nil, 4))
	if got := nextLine(t, p); got["id"] != 4.0 {
		t.Fatalf("reply %v, want none for the cancelled call", got)
	}
	if _, err := os.Stat(filepath.Join(r.StateDir, "journal.jsonl")); err == nil {
		t.Errorf("the cancelled write was journaled: %v", r.Lines("journal.jsonl"))
	}
}

func TestACancelledPollDoesNotWaitForItsNextSample(t *testing.T) {
	t.Parallel()
	r := verifiedRig(t)
	p := r.Srv.Proc()
	send(t, p, toolCall("n4_poll", Args{"query": "select name from control:ControlPoint", "samples": 3, "interval_s": 10}, 1))
	time.Sleep(time.Second) // inside the wait for the second sample
	send(t, p, cancelled(1), RPC("blackbox/sync", nil, 2))
	if got := nextLine(t, p); got["id"] != 2.0 {
		t.Fatalf("reply %v", got)
	}
}
