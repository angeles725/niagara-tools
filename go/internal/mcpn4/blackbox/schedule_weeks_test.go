package blackbox

// Week-of-month values 13 to 15 ("7 Days Before Last 7 / 14 / 21") exist on 4.15 only (#1335): a
// rule that uses one above the station's own range maximum is refused before anything is sent,
// n4_list_schedule_kinds marks exactly those three, and a write that uses them says what they do
// to an export.

import (
	"strings"
	"sync/atomic"
	"testing"
)

const exportNote = "not exportable to a station older than 4.15.5"

func weekEvent(rule map[string]any, kind string) map[string]any {
	return map[string]any{"name": "Block", "kind": kind, "rule": rule,
		"ranges": []any{map[string]any{"start": "08:00", "end": "09:00", "value": true}}}
}

func weekRig(t *testing.T, max int) *Rig {
	r := scheduleWriteRig(t)
	r.Station.SetRegistry(weekRegistry(t, max))
	return r
}

func schedNotes(out map[string]any) string {
	if p, ok := out["plan"].(map[string]any); ok {
		return strings.Join(strs(p["notes"]), "\n")
	}
	return strings.Join(strs(out["notes"]), "\n")
}

func TestWeekValueAboveTheStationsRangeIsRefusedWithoutSendingAnything(t *testing.T) {
	t.Parallel()
	r := weekRig(t, 12)
	sent := countSyncs(r)
	cases := map[string]Args{
		"week_and_day": {"add_special_event": []any{weekEvent(map[string]any{"week": "before_last7", "weekday": "monday"}, "week_and_day")}},
		"custom":       {"add_special_event": []any{weekEvent(map[string]any{"weeks": []any{"week1", "before_last14"}}, "custom")}},
	}
	for name, extra := range cases {
		text := r.Srv.Err("n4_set_schedule", setSchedule("BoolSch", extra))
		for _, want := range []string{"week-of-month value 1", "above this station's maximum 12", "4.15"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: missing %q in %q", name, want, text)
			}
		}
	}
	text := r.Srv.Err("n4_set_schedule", setSchedule("Cal", Args{"add_date": []any{
		map[string]any{"name": "Late", "kind": "week_and_day", "rule": map[string]any{"week": "before_last21"}}}}))
	if !strings.Contains(text, "add_date[0].rule.week") || !strings.Contains(text, "value 15") ||
		!strings.Contains(text, "maximum 12") {
		t.Errorf("add_date: %q", text)
	}
	if n := atomic.LoadInt64(sent); n != 0 {
		t.Errorf("%d op(s) were sent", n)
	}
	// n4_set_schedule's own execution is refused the same way, with no token involved
	if text := r.Srv.Err("n4_set_schedule", setSchedule("BoolSch", Args{"dry_run": false, "confirmation_token": "x",
		"add_special_event": cases["custom"]["add_special_event"]})); !strings.Contains(text, "maximum 12") {
		t.Errorf("execution: %q", text)
	}
}

func TestWeekValueAtTheStationsMaximumIsAcceptedWithoutAnExportNote(t *testing.T) {
	t.Parallel()
	r := weekRig(t, 12)
	ev := weekEvent(map[string]any{"week": "calendarWeek6", "weekday": "monday"}, "week_and_day")
	out := r.Srv.OK("n4_set_schedule", setSchedule("BoolSch", Args{"add_special_event": []any{ev}}))
	if strings.Contains(schedNotes(out), exportNote) {
		t.Errorf("notes = %s", schedNotes(out))
	}
	if run := r.Srv.RunWrite("n4_set_schedule", setSchedule("BoolSch", Args{"add_special_event": []any{ev}})); run["verdict"] != "verified" {
		t.Errorf("verdict %v", run["verdict"])
	}
}

func TestWeekValueUpToFifteenIsAcceptedOn415WithTheExportNote(t *testing.T) {
	t.Parallel()
	r := weekRig(t, 15)
	ev := weekEvent(map[string]any{"week": "before_last21", "weekday": "monday"}, "week_and_day")
	args := setSchedule("BoolSch", Args{"add_special_event": []any{ev}})
	if got := schedNotes(r.Srv.OK("n4_set_schedule", args)); !strings.Contains(got, exportNote) {
		t.Errorf("dry run notes = %q", got)
	}
	out := r.Srv.RunWrite("n4_set_schedule", args)
	if out["verdict"] != "verified" || !strings.Contains(schedNotes(out), exportNote) {
		t.Errorf("verdict %v, notes %q", out["verdict"], schedNotes(out))
	}
	added := objects(readSchedule(r, "BoolSch")["special_events"])
	if got := jsonOf(t, added[len(added)-1]["rule"]); got != canon(t, `{"month":"*","week":"before_last21","weekday":"monday"}`) {
		t.Errorf("rule = %s", got)
	}
}

// A range the registry does not give is never guessed: nothing is refused, and the note says so.
func TestWeekValueIsNotRefusedWhenTheStationRangeIsUnknown(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	ev := weekEvent(map[string]any{"week": "before_last7", "weekday": "monday"}, "week_and_day")
	got := schedNotes(r.Srv.OK("n4_set_schedule", setSchedule("BoolSch", Args{"add_special_event": []any{ev}})))
	if !strings.Contains(got, exportNote) || !strings.Contains(got, "not checked") {
		t.Errorf("notes = %q", got)
	}
}

// Every other rule is unchanged, on a 4.14 range too.
func TestWeekValuesBelowThirteenAreUnchanged(t *testing.T) {
	t.Parallel()
	r := weekRig(t, 12)
	ev := weekEvent(map[string]any{"week": "last7days", "weekday": "friday"}, "week_and_day")
	out := r.Srv.OK("n4_set_schedule", setSchedule("BoolSch", Args{"add_special_event": []any{ev}}))
	if got := schedNotes(out); strings.Contains(got, "4.15") {
		t.Errorf("notes = %q", got)
	}
}

func TestListScheduleKindsMarksExactlyWeekValues13To15(t *testing.T) {
	t.Parallel()
	r := NewRig(t, nil)
	events := objects(r.Srv.OK("n4_list_schedule_kinds", Args{})["event_kinds"])
	marked := map[string]bool{}
	for _, e := range events {
		for _, f := range objects(e["fields"]) {
			details, has := f["value_details"]
			if f["name"] != "week" && f["name"] != "weeks" {
				if has {
					t.Errorf("%v.%v has value_details", e["name"], f["name"])
				}
				continue
			}
			if e["name"] == "week_and_day" || e["name"] == "custom" {
				got := []string{}
				for _, d := range objects(details) {
					got = append(got, d["value"].(string))
					if d["since"] != "4.15" || d["description"] == "" || d["description"] == nil {
						t.Errorf("detail = %v", d)
					}
				}
				if strings.Join(got, ",") != "before_last7,before_last14,before_last21" {
					t.Errorf("%v.%v marks %v", e["name"], f["name"], got)
				}
				marked[e["name"].(string)] = true
			}
		}
	}
	if len(marked) != 2 {
		t.Errorf("marked in %v", marked)
	}
}
