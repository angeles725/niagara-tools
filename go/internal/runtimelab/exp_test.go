package runtimelab

import (
	"fmt"
	"strings"
	"testing"
)

func runOnly(t *testing.T, l *lab, n string, extra ...string) map[string]any {
	t.Helper()
	code, out, errs := l.do(l.base(append([]string{"--only", n}, extra...)...)...)
	if code != ExitOK {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	return l.report(n)
}

// Rule (LAB-3): the report holds the raw log of the action, the reading follows from it, and the engine must have been
// busy when both posts were made, else the run is inconclusive and says so.
func TestExperiment3ReadsTheCoalescingWinner(t *testing.T) {
	for mode, want := range map[string]string{"first": "first-wins", "last": "last-wins", "both": "both-ran"} {
		t.Run(mode, func(t *testing.T) {
			l := newLab(t)
			t.Setenv("FAKE_COALESCE", mode)
			o := obs(runOnly(t, l, "3"))
			if o["reading"] != want || o["engine_busy_at_posts"] != true {
				t.Errorf("observations: %v", o)
			}
			if mode == "first" && o["received"] != "1" || mode == "last" && o["received"] != "2" ||
				mode == "both" && o["received"] != "1,2" {
				t.Errorf("received %v", o["received"])
			}
		})
	}
	l := newLab(t)
	t.Setenv("FAKE_NO_QUEUE", "1")
	r := runOnly(t, l, "3")
	note, _ := r["note"].(string)
	if r["status"] != "inconclusive" || obs(r)["reading"] != "inconclusive" || !strings.Contains(note, "engine") {
		t.Errorf("report: %v", r)
	}
}

// Rule (LAB-5): a write to a component whose monitor is held is timed; it is blocked until the hold ends, or it hangs.
func TestExperiment5TimesTheWriteAgainstTheHeldMonitor(t *testing.T) {
	l := newLab(t)
	o := obs(runOnly(t, l, "5"))
	ms, _ := o["probe_write_ms"].(float64)
	if o["reading"] != "write blocked until the hold ended" || o["timed_out"] != false || ms < 100 {
		t.Errorf("observations: %v", o)
	}
	l = newLab(t)
	t.Setenv("FAKE_DEADLOCK", "1")
	r := runOnly(t, l, "5")
	if o := obs(r); o["reading"] != "write hung (call timeout)" || o["timed_out"] != true {
		t.Errorf("observations: %v", o)
	}
}

// Rule (LAB-2): the slow write is timed against the quick one, a parallel reader's timeline is kept, the thread the
// station reports is recorded raw, and a jcmd dump is taken only when --jcmd and --jvm-pid are given.
func TestExperiment2TimesTheSlowChangedAndKeepsTheThreads(t *testing.T) {
	l := newLab(t)
	r := runOnly(t, l, "2")
	o := obs(r)
	slow, _ := o["slow_write_ms"].(float64)
	quick, _ := o["quick_write_ms"].(float64)
	if slow < 150 || quick >= slow || o["threads_slow"] != "changed=FakeWeb-1" || o["jcmd"] != nil {
		t.Errorf("observations: %v", o)
	}
	if reads, _ := o["parallel_reads"].(float64); reads < 1 {
		t.Errorf("no parallel reads: %v", o)
	}
	l = newLab(t)
	o = obs(runOnly(t, l, "2", "--jcmd", l.jcmd, "--jvm-pid", "4242"))
	dump, _ := o["jcmd"].(map[string]any)
	if dump == nil || !strings.Contains(fmt.Sprint(dump["thread_print"]), "FakeWeb-1") || dump["pid"] != "4242" {
		t.Errorf("jcmd: %v", o["jcmd"])
	}
}

// Rule (LAB-1): two sessions with two accounts write one slot; the report holds both writes, the measured gap, the
// final value and the audit rows.
func TestExperiment1WritesOneSlotFromTwoUsers(t *testing.T) {
	l := newLab(t)
	r := runOnly(t, l, "1", "--credential-env-b", "LABB", "--gap-ms", "20")
	o := obs(r)
	writes, _ := o["writes"].([]any)
	if len(writes) != 2 || o["final_value"] == nil || o["audit_rows"] == nil {
		t.Fatalf("observations: %v", o)
	}
	users := fmt.Sprint(writes)
	if !strings.Contains(users, "MCP_N4") || !strings.Contains(users, "LABB") {
		t.Errorf("writes: %s", users)
	}
}
