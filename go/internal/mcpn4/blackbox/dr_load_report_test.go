package blackbox

// n4_dr_load_report (#1308): which components feed the DataRecoveryService most, and which slots are
// candidates for the Non-Critical flag. Read-only; the page is read once per call and the tool refuses
// to repeat inside a short window. The page fixture is in the layout the tool assumes (not captured
// on a controller): a "Data recovery Sources" table of the recent events, one row each.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const drPath = "sysManagers/dataRecoveryManager"

// drPage builds the page: the metrics, the flushes, the events (source, slot path, bytes) and the alarm events.
func drPage(events [][3]string, alarms ...string) boxstation.SpyPage {
	var b strings.Builder
	b.WriteString("<html><body><table><tr><th colspan='2'>Data recovery Performance Metrics</th></tr><tr><td>flushes</td><td>12</td></tr></table>" +
		"<table><tr><th colspan='2'>Last 10 flushes</th></tr><tr><td>1</td><td>4096</td></tr></table>" +
		"<table><tr><th colspan='3'>Data recovery Sources: recent events (limit 200)</th></tr><tr><th>Source</th><th>Slot Path</th><th>Bytes</th></tr>")
	for _, e := range events {
		b.WriteString("<tr><td>" + e[0] + "</td><td>" + e[1] + "</td><td>" + e[2] + "</td></tr>")
	}
	b.WriteString("</table>")
	if len(alarms) > 0 {
		b.WriteString("<table><tr><th colspan='2'>Alarm Events Recently Recorded</th></tr><tr><th>Time</th><th>Source</th></tr>")
		for _, a := range alarms {
			b.WriteString("<tr><td>10:00</td><td>" + a + "</td></tr>")
		}
		b.WriteString("</table>")
	}
	return boxstation.SpyPage{Body: []byte(b.String() + "</body></html>")}
}

// drRep repeats the row n times.
func drRep(n int, source, path, bytes string) [][3]string {
	out := make([][3]string, n)
	for i := range out {
		out[i] = [3]string{source, path, bytes}
	}
	return out
}

// drRig is a connected servlet rig with the components the events name: Calc (a calculated out), Zone
// (a setpoint), Src linked into Tgt.in1; Gone is not on the station.
func drRig(t *testing.T, page boxstation.SpyPage) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	r.Add("3", "Calc", "")
	r.Add("3", "Zone", "")
	src, tgt := r.Add("3", "Src", ""), r.Add("3", "Tgt", "")
	r.Link(src, "out", tgt, "in1")
	shxServeSpy(sv, drPath, page)
	return r, sv
}

func drEvents() [][3]string {
	var ev [][3]string
	for _, part := range [][][3]string{drRep(6, "component", "slot:/Folder/Calc/out", "40"), drRep(3, "component", "slot:/Folder/Calc/in1", "40"),
		drRep(7, "component", "slot:/Folder/Zone/setpoint", "40"), drRep(8, "component", "slot:/Folder/Tgt/in1", "40"),
		drRep(9, "component", "slot:/Folder/Gone/value", "40")} {
		ev = append(ev, part...)
	}
	return ev
}

func drReport(r *Rig) map[string]any { r.T.Helper(); return r.Srv.OK("n4_dr_load_report", nil) }

func TestDRLoadReportRanksTheSourcesByEventsWithCountsAndBytes(t *testing.T) {
	t.Parallel()
	r, sv := drRig(t, drPage(drEvents(), "slot:/Folder/Alarmed"))
	out := drReport(r)
	var got []string
	for _, row := range objects(out["ranked"]) {
		got = append(got, row["slot_path"].(string)+" "+asJSONText(t, row["events"])+" "+asJSONText(t, row["bytes"])+" "+row["source"].(string))
	}
	want := []string{"slot:/Folder/Gone/value 9 360 component", "slot:/Folder/Tgt/in1 8 320 component", "slot:/Folder/Zone/setpoint 7 280 component",
		"slot:/Folder/Calc/out 6 240 component", "slot:/Folder/Calc/in1 3 120 component"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("ranked = %v", got)
	}
	if out["events_read"] != 33.0 || out["status"] != "ok" {
		t.Errorf("events_read %v status %v", out["events_read"], out["status"])
	}
	if alarms := out["alarm_events"].(map[string]any); alarms["count"] != 1.0 {
		t.Errorf("alarm_events = %v", alarms)
	}
	if reqs := shxSpyRequests(sv); len(reqs) != 1 || !strings.Contains(reqs[0], drPath) {
		t.Errorf("the page is read once: %v", reqs)
	}
}

func TestDRLoadReportListsOnlyRebuildableSlotsAsCandidatesAndSaysWhyTheOthersAreNot(t *testing.T) {
	t.Parallel()
	r, _ := drRig(t, drPage(drEvents()))
	out := drReport(r)
	cands := objects(out["non_critical_candidates"])
	if len(cands) != 1 || cands[0]["slot_path"] != "slot:/Folder/Calc/out" || cands[0]["events"] != 6.0 || cands[0]["why"] == nil {
		t.Errorf("non_critical_candidates = %v", out["non_critical_candidates"])
	}
	reasons := map[string]string{}
	for _, e := range objects(out["excluded"]) {
		reasons[e["slot_path"].(string)] = e["reason"].(string)
	}
	for path, needle := range map[string]string{"slot:/Folder/Zone/setpoint": "setpoint", "slot:/Folder/Tgt/in1": "link",
		"slot:/Folder/Gone/value": "could not be read", "slot:/Folder/Calc/in1": "events"} {
		if !strings.Contains(reasons[path], needle) {
			t.Errorf("excluded[%s] = %q, want %q", path, reasons[path], needle)
		}
	}
}

func TestDRLoadReportStatesThatTheListIsTheLastEventsAndNotARate(t *testing.T) {
	t.Parallel()
	r, _ := drRig(t, drPage(drEvents()))
	note, _ := drReport(r)["window_note"].(string)
	if !strings.Contains(note, "200 events") || !strings.Contains(note, "not a rate") || !strings.Contains(note, "Non-Critical") {
		t.Errorf("window_note = %q", note)
	}
}

func TestDRLoadReportWithNoEventsIsAnEmptyListAndNotAnError(t *testing.T) {
	t.Parallel()
	r, _ := drRig(t, drPage(nil))
	out := drReport(r)
	if len(objects(out["ranked"])) != 0 || len(objects(out["non_critical_candidates"])) != 0 || out["events_read"] != 0.0 || out["status"] != "ok" {
		t.Errorf("reply = %v", out)
	}
}

func TestDRLoadReportOnAStationWithoutThePageIsNotApplicable(t *testing.T) {
	t.Parallel()
	r, sv := servletRig(t, nil) // a Supervisor: the spy tree has no such page
	_ = sv
	out := drReport(r)
	if out["status"] != "not_applicable" || !strings.Contains(out["reason"].(string), "Supervisor") || len(objects(out["ranked"])) != 0 {
		t.Errorf("reply = %v", out)
	}
}

func TestDRLoadReportRefusesToRepeatInsideTheWindowBecauseThePageHoldsTheBlockMonitor(t *testing.T) {
	t.Parallel()
	r, sv := drRig(t, drPage(drEvents()))
	drReport(r)
	msg := r.Srv.Err("n4_dr_load_report", nil)
	if !strings.Contains(msg, "block monitor") || !strings.Contains(msg, "again") {
		t.Errorf("refusal = %q", msg)
	}
	if reqs := shxSpyRequests(sv); len(reqs) != 1 {
		t.Errorf("a refused call read the page: %v", reqs)
	}
}

func TestDRLoadReportSaysAPageItCannotReadIsNotRecognizedAndNeverReportsAnEmptyLoad(t *testing.T) {
	t.Parallel()
	r, _ := drRig(t, boxstation.SpyPage{Body: []byte("<html><body><table><tr><th>Other</th></tr><tr><td>x</td></tr></table></body></html>")})
	out := drReport(r)
	if out["status"] != "not_recognized" || out["ranked"] != nil || out["hint"] == nil {
		t.Errorf("reply = %v", out)
	}
}

func TestDRLoadReportIsReadOnly(t *testing.T) {
	t.Parallel()
	r, _ := drRig(t, drPage(drEvents()))
	out := drReport(r)
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s", key)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
}
