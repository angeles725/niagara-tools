package blackbox

// An imported schedule (it has a child named ext) is owned by another station: n4_set_schedule
// refuses to write it unless allow_imported is true (#1334), at the dry run, before any token.

import (
	"strings"
	"sync/atomic"
	"testing"
)

const importedSentence = "this schedule is imported; its master overwrites a local edit at its next change or pull"

// importedRig is a write rig whose BoolSch and Cal each have an ext child.
func importedRig(t *testing.T) *Rig {
	r := scheduleWriteRig(t)
	for _, name := range []string{"BoolSch", "Cal"} {
		r.Add(scheduleHandle(r, name), "ext", "niagaraDriver:NiagaraScheduleImportExt")
	}
	return r
}

// importedWrites is one call of each of the five writes the rule covers, on the schedule it needs.
func importedWrites() map[string]struct {
	name  string
	extra Args
} {
	type call = struct {
		name  string
		extra Args
	}
	return map[string]call{
		"weekly": {"BoolSch", Args{"weekly": map[string]any{"monday": []any{
			map[string]any{"start": "08:00", "end": "09:00", "value": true}}}}},
		"add_special_event":    {"BoolSch", Args{"add_special_event": []any{shutdown}}},
		"remove_special_event": {"BoolSch", Args{"remove_special_event": []any{"Probe"}}},
		"add_date": {"Cal", Args{"add_date": []any{map[string]any{"name": "Fridays", "kind": "week_and_day",
			"rule": map[string]any{"weekday": "friday"}}}}},
		"remove_date": {"Cal", Args{"remove_date": []any{"NewYear"}}},
	}
}

func TestAnImportedScheduleIsRefusedByEachWriteAndNothingIsSent(t *testing.T) {
	t.Parallel()
	r := importedRig(t)
	sent := countSyncs(r)
	for name, c := range importedWrites() {
		text := r.Srv.Err("n4_set_schedule", setSchedule(c.name, c.extra)) // the dry run
		if !strings.Contains(text, importedSentence) {
			t.Errorf("%s dry run: %q", name, text)
		}
		args := setSchedule(c.name, c.extra)
		args["dry_run"], args["confirmation_token"] = false, "x"
		if text := r.Srv.Err("n4_set_schedule", args); !strings.Contains(text, importedSentence) {
			t.Errorf("%s execution: %q", name, text)
		}
	}
	if n := atomic.LoadInt64(sent); n != 0 {
		t.Errorf("%d op(s) were sent", n)
	}
}

func TestAllowImportedWritesAnywayAndRepeatsTheSentence(t *testing.T) {
	t.Parallel()
	for name, c := range importedWrites() {
		r := importedRig(t)
		args := setSchedule(c.name, Args{"allow_imported": true})
		for k, v := range c.extra {
			args[k] = v
		}
		if got := schedNotes(r.Srv.OK("n4_set_schedule", args)); !strings.Contains(got, importedSentence) {
			t.Errorf("%s dry run notes = %q", name, got)
		}
		out := r.Srv.RunWrite("n4_set_schedule", args)
		if out["verdict"] != "verified" || !strings.Contains(schedNotes(out), importedSentence) {
			t.Errorf("%s: verdict %v, notes %q", name, out["verdict"], schedNotes(out))
		}
	}
}

func TestAPlainScheduleIsWrittenAsBeforeWithOrWithoutAllowImported(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	week := Args{"weekly": map[string]any{"monday": []any{map[string]any{"start": "08:00", "end": "09:00", "value": true}}}}
	for _, extra := range []Args{{}, {"allow_imported": true}} {
		args := setSchedule("BoolSch", week)
		for k, v := range extra {
			args[k] = v
		}
		if got := schedNotes(r.Srv.OK("n4_set_schedule", args)); strings.Contains(got, "imported") {
			t.Errorf("notes = %q", got)
		}
		out := r.Srv.RunWrite("n4_set_schedule", args)
		if out["verdict"] != "verified" || strings.Contains(schedNotes(out), "imported") {
			t.Errorf("verdict %v, notes %q", out["verdict"], schedNotes(out))
		}
	}
}
