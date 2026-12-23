package blackbox

// n4_set_schedule expect_last_modified (#1332): the write is refused, before the first set, when
// the schedule's lastModified is no longer the value the caller read.

import (
	"strings"
	"sync/atomic"
	"testing"
)

const moved = "2026-12-12T09:30:00.000-06:00"

// stampSchedule sets the lastModified slot of the Folder child name, as a save of the editor does.
func stampSchedule(r *Rig, name, value string) {
	r.Set(scheduleHandle(r, name), "lastModified", map[string]any{"nm": "p", "n": "lastModified", "t": "baja:AbsTime", "v": value})
}

func batchCount(r *Rig) int {
	return len(objects(r.Srv.OK("n4_list_batches", Args{})["batches"]))
}

func mondayRange() Args {
	return Args{"weekly": map[string]any{"monday": []any{map[string]any{"start": "08:00", "end": "09:00", "value": true}}}}
}

func TestExpectLastModifiedEqualProceedsAndTheReplyChainsTheNextWrite(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	read := readSchedule(r, "BoolSch")["last_modified"].(string)
	args := setSchedule("BoolSch", mondayRange())
	args["expect_last_modified"] = read
	dry := r.Srv.OK("n4_set_schedule", args)
	check := dry["expect_last_modified"].(map[string]any)
	if check["expected"] != read || check["current"] != read || check["match"] != true ||
		!strings.Contains(check["note"].(string), "narrows the window and does not close it") {
		t.Errorf("dry run check = %v", check)
	}
	out := r.Srv.RunWrite("n4_set_schedule", args)
	now := readSchedule(r, "BoolSch")["last_modified"] // the write moved it (the station's modified())
	if out["verdict"] != "verified" || out["last_modified"] != now || now == read {
		t.Fatalf("verdict %v, last_modified %v, read now %v (before %v)", out["verdict"], out["last_modified"], now, read)
	}
	next := setSchedule("BoolSch", mondayRange())
	next["expect_last_modified"] = out["last_modified"] // chained from the reply, no read in between
	if out := r.Srv.RunWrite("n4_set_schedule", next); out["verdict"] != "verified" {
		t.Errorf("chained: verdict %v", out["verdict"])
	}
}

func TestExpectLastModifiedDifferentRefusesWithBothValuesAndSendsNothing(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	read := readSchedule(r, "BoolSch")["last_modified"].(string)
	args := setSchedule("BoolSch", mondayRange())
	args["expect_last_modified"] = read
	token := r.Srv.OK("n4_set_schedule", args)["confirmation_token"] // the dry run, before the editor saves
	stampSchedule(r, "BoolSch", moved)
	sent, batches := countSyncs(r), batchCount(r)
	for name, call := range map[string]Args{"dry run": args, "execution": {"dry_run": false, "confirmation_token": token}} {
		a := setSchedule("BoolSch", mondayRange())
		a["expect_last_modified"] = read
		for k, v := range call {
			a[k] = v
		}
		text := r.Srv.Err("n4_set_schedule", a)
		for _, want := range []string{"stale_schedule", read, moved, "nothing was sent"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: missing %q in %q", name, want, text)
			}
		}
	}
	if n := atomic.LoadInt64(sent); n != 0 || batchCount(r) != batches {
		t.Errorf("%d op(s) sent, batches %d -> %d", n, batches, batchCount(r))
	}
	// the refusal consumed no token: with the schedule as read, the same token executes
	stampSchedule(r, "BoolSch", read)
	run := args
	run["dry_run"], run["confirmation_token"] = false, token
	if out := r.Srv.OK("n4_set_schedule", run); out["verdict"] != "verified" {
		t.Errorf("the token did not survive the refusal: %v", out["verdict"])
	}
}

func TestExpectLastModifiedAbsentLeavesTheCallAsItWas(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	dry := r.Srv.OK("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	if _, has := dry["expect_last_modified"]; has || strings.Contains(schedNotes(dry), "window") {
		t.Errorf("dry run = %v", dry["plan"])
	}
	out := r.Srv.RunWrite("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	if _, has := out["expect_last_modified"]; has || out["verdict"] != "verified" {
		t.Errorf("run: verdict %v, key present %v", out["verdict"], has)
	}
	if now := readSchedule(r, "BoolSch")["last_modified"]; out["last_modified"] != now {
		t.Errorf("last_modified = %v, the read says %v", out["last_modified"], now)
	}
}

func TestExpectLastModifiedIsRefusedOnATriggerSchedule(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	sent := countSyncs(r)
	args := setSchedule("TrigSch", Args{"times": []any{"07:00"}})
	args["expect_last_modified"] = "2026-11-15T22:13:48.318-06:00"
	text := r.Srv.Err("n4_set_schedule", args)
	if !strings.Contains(text, "expect_last_modified") || !strings.Contains(text, "trigger schedule") ||
		!strings.Contains(text, "lastModified") {
		t.Errorf("text = %q", text)
	}
	if n := atomic.LoadInt64(sent); n != 0 {
		t.Errorf("%d op(s) sent", n)
	}
	delete(args, "expect_last_modified") // the same call without the argument still works
	if out := r.Srv.RunWrite("n4_set_schedule", args); out["verdict"] != "verified" {
		t.Errorf("verdict %v", out["verdict"])
	}
}

func TestExpectLastModifiedEmptyIsRefused(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	args := setSchedule("BoolSch", mondayRange())
	args["expect_last_modified"] = ""
	if text := r.Srv.Err("n4_set_schedule", args); !strings.Contains(text, "expect_last_modified") {
		t.Errorf("text = %q", text)
	}
}
