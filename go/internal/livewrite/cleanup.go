package livewrite

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// batch is one executed write of the fixture: the tool and the batch id that rolls it back.
type batch struct{ tool, id string }

// executedBatches are the batches the fixture run executed, in the order they were made.
func executedBatches(upOut string) (out []batch) {
	data, _ := os.ReadFile(upOut)
	for _, ln := range bytes.Split(data, []byte("\n")) {
		v, err := decode(ln)
		if err != nil || get(v, "phase") != "execute" {
			continue
		}
		res, isObj := get(v, "result").(map[string]any)
		if id, _ := res["batch_id"].(string); isObj && id != "" {
			out = append(out, batch{show(get(v, "tool")), id})
		}
	}
	return out
}

// rolledBack is true when the reply of an n4_rollback call says its execute phase had no error.
func rolledBack(replyFile string) bool {
	data, _ := os.ReadFile(replyFile)
	ok := false
	for _, ln := range bytes.Split(data, []byte("\n")) {
		if v, err := decode(ln); err == nil && get(v, "tool") == "n4_rollback" && get(v, "phase") == "execute" {
			ok = get(v, "error") == false
		}
	}
	return ok
}

// cleanup runs on success, failure and interruption: the fixture is rolled back newest batch first, the end state read
// and compared with the start. rc is the exit code so far; the result is the final one. A run that leaves anything
// behind keeps its work dir and says so.
func (l *lwc) cleanup(rc int) int {
	l.bound = l.opt.cleanupTimeout
	l.ctx, l.cancel = context.WithCancel(context.Background()) // a signal that ended the run does not end its cleanup
	bad := false
	if l.started {
		l.say("cleanup: rolling the fixture back, newest batch first")
		bad = !l.rollback()
		if st, err := os.Stat(filepath.Join(l.work, "start.state")); err == nil && st.Size() > 0 {
			bad = !l.compareEnd() || bad
		}
	}
	if bad && rc == 0 {
		rc = ExitFail
	}
	if !bad && rc == 0 {
		os.RemoveAll(l.work)
	} else {
		l.err("work dir kept: %s (batches.tsv lists the batch ids; n4call.err the server errors)", l.work)
	}
	return rc
}

// rollback undoes every executed batch, newest first, and says whether every one went.
func (l *lwc) rollback() (ok bool) {
	ok = true
	upOut := filepath.Join(l.work, "up.out")
	batches := executedBatches(upOut)
	if st, err := os.Stat(upOut); err == nil && st.Size() > 0 { // batches.tsv exists whenever the fixture run answered
		os.WriteFile(filepath.Join(l.work, "batches.tsv"), nil, 0o600)
	}
	var tsv strings.Builder
	for _, b := range batches {
		tsv.WriteString(b.tool + "\t" + b.id + "\n")
	}
	if len(batches) == 0 {
		l.say("  no batch was executed: nothing to roll back")
		return true
	}
	os.WriteFile(filepath.Join(l.work, "batches.tsv"), []byte(tsv.String()), 0o600)
	for n := 1; n <= len(batches); n++ {
		b := batches[len(batches)-n]
		calls, out := filepath.Join(l.work, fmt.Sprintf("rb.%d.calls", n)), filepath.Join(l.work, fmt.Sprintf("rb.%d.out", n))
		writeCalls(calls, []string{line(obj{{"tool", "n4_connect"}, {"args", obj{{"station", l.t.station}, {"expected_station", l.t.station}}}}),
			line(obj{{"tool", "n4_rollback"}, {"write", true}, {"execute", true}, {"args", obj{{"batch_id", b.id}}}})})
		rc := l.n4call(calls, out, "--execute", "--allow-destructive")
		if rc == 0 && rolledBack(out) {
			l.say("  rolled back %s batch %s", b.tool, b.id)
			continue
		}
		ok = false
		if rc == 124 || rc == 137 {
			l.err("  the rollback of batch %s timed out after %ss (--cleanup-timeout)", b.id, l.opt.cleanupTimeout)
		}
		l.err("  ROLLBACK FAILED for %s batch %s: remove it by hand (n4_rollback batch_id=%s)", b.tool, b.id, b.id)
	}
	return ok
}

// compareEnd reads the end state and compares it with the start; a difference is printed as a diff.
func (l *lwc) compareEnd() bool {
	diff := filepath.Join(l.work, "state.diff")
	if l.snapshot("end") {
		cmd := exec.Command("diff", "-u", filepath.Join(l.work, "start.state"), filepath.Join(l.work, "end.state"))
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		os.WriteFile(diff, out.Bytes(), 0o600)
		if err == nil {
			l.say("end state equals start state")
			return true
		}
	}
	l.err("END STATE DIFFERS FROM START STATE (or could not be read); diff:")
	if data, err := os.ReadFile(diff); err == nil {
		for _, ln := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
			fmt.Fprintf(l.s.Err, "    %s\n", ln)
		}
	}
	return false
}
