package blackbox

// n4_set_schedule settle_seconds, out_after and settled (#1336): after the sets and the read-back
// the tool polls what the schedule outputs, and says when the station is expected to delete an
// expired event it was told to add.

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// afterTheWrite runs fn on every load of the schedule that follows the first write, with the
// number of that load (1 is the read-back's), while the station is locked. The SystemService load a
// write reply makes for its auto-save note (#1337) is not a load of the schedule.
func afterTheWrite(r *Rig, fn func(st *boxstation.Station, n int)) *int64 {
	var wrote bool
	var loads int64
	r.Station.SetFaults(boxstation.Faults{Refuse: func(st *boxstation.Station, sck string, arg map[string]any) error {
		ord, _ := arg["o"].(string)
		switch {
		case sck == "syncTo":
			wrote = true
		case sck == "loadSlots" && wrote && !strings.Contains(ord, "PlatformServices"):
			fn(st, int(atomic.AddInt64(&loads, 1)))
		}
		return nil
	}})
	return &loads
}

func setSchedOut(st *boxstation.Station, name, value string) {
	st.Root().Child("Folder").Child(name).Child("out").Child("value").Value = value
}

func outAfter(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	got, ok := out["out_after"].(map[string]any)
	if !ok {
		t.Fatalf("out_after = %v", out["out_after"])
	}
	return got
}

func TestSettleReportsTheNewOutputOnceTwoReadsAgree(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	afterTheWrite(r, func(st *boxstation.Station, n int) {
		if n == 2 { // the station recalculates between the read-back and the first poll
			setSchedOut(st, "BoolSch", "false")
		}
	})
	out := r.Srv.RunWrite("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	if out["verdict"] != "verified" || out["settled"] != true {
		t.Fatalf("verdict %v, settled %v", out["verdict"], out["settled"])
	}
	after := outAfter(t, out)
	if got := jsonOf(t, after["out"]); got != canon(t, `{"value":false,"status":"ok"}`) {
		t.Errorf("out = %s", got)
	}
	for _, k := range []string{"last_modified", "out_source", "next_time", "next_value"} {
		if _, ok := after[k]; !ok {
			t.Errorf("out_after lacks %s: %v", k, after)
		}
	}
	if len(after) != 5 || after["out_source"] != "Special Event: Probe" {
		t.Errorf("out_after = %v", after)
	}
}

func TestSettleThatNeverStabilisesSaysSoWithTheLastReadingAndPollsAtMostSettleSeconds(t *testing.T) {
	// serial: the number of polls made in 1 s decides the last reading
	r := scheduleWriteRig(t)
	flip := "false"
	loads := afterTheWrite(r, func(st *boxstation.Station, n int) {
		if n >= 2 {
			setSchedOut(st, "BoolSch", flip)
			flip = map[string]string{"false": "true", "true": "false"}[flip]
		}
	})
	args := setSchedule("BoolSch", mondayRange())
	args["settle_seconds"] = 1
	out := r.Srv.RunWrite("n4_set_schedule", args)
	if out["verdict"] != "verified" || out["settled"] != false {
		t.Fatalf("verdict %v, settled %v", out["verdict"], out["settled"])
	}
	if got := outAfter(t, out)["out"].(map[string]any)["value"]; got != true { // the last flip (the 4th poll) set it true
		t.Errorf("last reading out = %v", got)
	}
	if n := atomic.LoadInt64(loads); n > 5 { // the read-back's load, then at most 4 polls in one second
		t.Errorf("%d loads after the write", n)
	}
}

func TestSettleSecondsZeroDoesNotPoll(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	loads := afterTheWrite(r, func(*boxstation.Station, int) {})
	args := setSchedule("BoolSch", mondayRange())
	args["settle_seconds"] = 0
	out := r.Srv.RunWrite("n4_set_schedule", args)
	if n := atomic.LoadInt64(loads); n != 1 || out["settled"] != false || out["out_after"] == nil {
		t.Errorf("loads %d, settled %v, out_after %v", n, out["settled"], out["out_after"])
	}
}

func TestSettleSecondsMustBeFromZeroTo30AndTheDryRunNeverPolls(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	for _, bad := range []any{-1, 31, "10"} {
		args := setSchedule("BoolSch", mondayRange())
		args["settle_seconds"] = bad
		if code := r.Srv.CallError("n4_set_schedule", args); code != -32602 {
			t.Errorf("%v: error code %d", bad, code)
		}
	}
	loads := afterTheWrite(r, func(*boxstation.Station, int) {})
	sent := countSyncs(r)
	dry := r.Srv.OK("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	if _, has := dry["out_after"]; has || atomic.LoadInt64(loads) != 0 || atomic.LoadInt64(sent) != 0 {
		t.Errorf("dry run: %v, loads %d", dry["out_after"], atomic.LoadInt64(loads))
	}
}

// A trigger schedule has no out: there is nothing to settle.
func TestSettleOfATriggerSchedulesHasNoOutput(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	out := r.Srv.RunWrite("n4_set_schedule", setSchedule("TrigSch", Args{"times": []any{"07:00"}}))
	if v, has := out["out_after"]; !has || v != nil || out["settled"] != nil || out["verdict"] != "verified" {
		t.Errorf("out_after %v (%v), settled %v, verdict %v", v, has, out["settled"], out["verdict"])
	}
}

var oldEvent = map[string]any{"name": "Old", "kind": "date", "rule": map[string]any{"year": 2020, "month": "jan", "day": 1},
	"ranges": []any{map[string]any{"start": "08:00", "end": "09:00", "value": true}}}

// removeOld is the station's cleanup: it deletes the expired event right after the write.
func removeOld(st *boxstation.Station, n int) {
	if n == 1 {
		events := st.Root().Child("Folder").Child("BoolSch").Child("schedule").Child("specialEvents")
		kept := events.Children[:0]
		for _, e := range events.Children {
			if e.Name != "Old" {
				kept = append(kept, e)
			}
		}
		events.Children = kept
	}
}

func TestAnExpiredEventThatTheStationDeletesIsRemovedByCleanupNotAMismatch(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	args := setSchedule("BoolSch", Args{"add_special_event": []any{oldEvent}, "allow_expired": true})
	if got := schedNotes(r.Srv.OK("n4_set_schedule", args)); !strings.Contains(got, "expected to delete") ||
		!strings.Contains(got, "'Old'") {
		t.Errorf("dry run notes = %q", got)
	}
	afterTheWrite(r, removeOld)
	out := r.Srv.RunWrite("n4_set_schedule", args)
	if out["verdict"] != "removed_by_cleanup" || jsonOf(t, out["removed_by_cleanup"]) != `["Old"]` ||
		!strings.Contains(schedNotes(out), "expected to delete") {
		t.Errorf("verdict %v, removed %v, notes %q", out["verdict"], out["removed_by_cleanup"], schedNotes(out))
	}
}

func TestACleanupThatIsOffOrNotAskedForStaysAMismatch(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	r.Set(scheduleHandle(r, "BoolSch"), "cleanupExpiredEvents",
		map[string]any{"nm": "p", "n": "cleanupExpiredEvents", "t": "baja:Boolean", "v": "false"})
	r.Station.Do(func(st *boxstation.Station) {
		st.ByHandle("3").Child("BoolSch").Child("cleanupExpiredEvents").Flags = "o1"
	})
	args := setSchedule("BoolSch", Args{"add_special_event": []any{oldEvent}, "allow_expired": true})
	if got := schedNotes(r.Srv.OK("n4_set_schedule", args)); strings.Contains(got, "expected to delete") {
		t.Errorf("cleanup off, notes = %q", got)
	}
	afterTheWrite(r, removeOld)
	if out := r.Srv.RunWrite("n4_set_schedule", args); out["verdict"] != "mismatch" || out["removed_by_cleanup"] != nil {
		t.Errorf("cleanup off: verdict %v", out["verdict"])
	}
}

func TestAnUnchangedCallDiffersOnlyByTheNewKeys(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	out := r.Srv.RunWrite("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	for _, k := range []string{"requested", "accepted", "observed", "verdict", "inverse", "batch_id"} {
		if _, ok := out[k]; !ok {
			t.Errorf("lost %s", k)
		}
	}
	if out["verdict"] != "verified" || out["settled"] != true || out["out_after"] == nil {
		t.Errorf("verdict %v, settled %v", out["verdict"], out["settled"])
	}
	if jsonOf(t, out["observed"]) != canon(t, `{"weekly":{"monday":[{"start":"08:00","end":"09:00","value":true}]}}`) {
		t.Errorf("observed = %s", jsonOf(t, out["observed"]))
	}
}
