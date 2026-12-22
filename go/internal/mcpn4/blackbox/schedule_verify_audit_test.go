package blackbox

// n4_set_schedule verify_audit (#1338): after the write and the read-back the tool reads the audit
// rows of the schedule written by the session's account since the write began, and says what their
// absence does not prove. The read is one extra GET of the AuditHistory; a failed read never fails
// the write; the dry run reads nothing.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// vaRows are two Changed rows of one save of BoolSch's Monday: one row per changed leaf, named by
// its path under the schedule (the shape the editor's save leaves, seen on a lab station).
const vaRows = "Timestamp,Operation,Target,Slot,Old,New,User\n" +
	"2026-12-12T09:00:00.100Z,Changed,slot:/Folder/BoolSch/schedule/week/monday/day/day0,finish,18:00,19:00,admin\n" +
	"2026-12-12T09:00:00.100Z,Changed,slot:/Folder/BoolSch/schedule/week/monday/day/day0,start,08:00,09:00,admin\n"

// vaNeedle matches the one audit read the tool makes (the columns of n4_read_audit's query).
const vaNeedle = "|bql:select timestamp.encodeToString, operation, target, slotName, oldValue, value, userName"

// vaRig is a write rig with the schedules and a servlet in front of the fake station.
func vaRig(t *testing.T, routes ...boxstation.OrdRoute) (*Rig, *boxstation.Servlets) {
	t.Helper()
	var sv *boxstation.Servlets
	r := scheduleRig(t, true, func(r *Rig, o *Options) {
		r.WriteOptions(o)
		sv = boxstation.ServeServlets(t, r.Station)
		o.Stations = map[string]string{StationName: sv.URL}
	})
	routeOrds(sv, routes...)
	return r, sv
}

func vaArgs() Args {
	a := setSchedule("BoolSch", mondayRange())
	a["verify_audit"] = true
	return a
}

// vaRequests are the audit reads the station was asked.
func vaRequests(sv *boxstation.Servlets) (out []string) {
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "AuditHistory") {
			out = append(out, o)
		}
	}
	return out
}

func vaFound(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	found, ok := out["audit_found"].(map[string]any)
	if !ok {
		t.Fatalf("audit_found = %v; notes %v", out["audit_found"], out["notes"])
	}
	return found
}

func vaLimits(t *testing.T, found map[string]any) {
	t.Helper()
	text := jsonOf(t, found["limits"])
	for _, want := range []string{"no rows proves nothing", "rolls", "no user", "rows from another path are not claimed",
		"not that nobody else's change was lost"} {
		if !strings.Contains(text, want) {
			t.Errorf("limits lack %q: %s", want, text)
		}
	}
}

func TestVerifyAuditReturnsTheRowsTheWriteLeftWithTheirCountAndTheLimits(t *testing.T) {
	t.Parallel()
	r, sv := vaRig(t, boxstation.OrdRoute{Needle: vaNeedle, Body: []byte(vaRows)})
	out := r.Srv.RunWrite("n4_set_schedule", vaArgs())
	if out["verdict"] != "verified" {
		t.Fatalf("verdict %v", out["verdict"])
	}
	found := vaFound(t, out)
	if found["row_count"] != float64(2) || found["truncated"] != false {
		t.Errorf("row_count %v, truncated %v", found["row_count"], found["truncated"])
	}
	rows := objects(found["rows"])
	if len(rows) != 2 || rows[0]["slot"] != "finish" || rows[0]["user"] != "admin" || rows[0]["operation"] != "Changed" ||
		rows[0]["old_value"] != "18:00" || rows[0]["value"] != "19:00" ||
		rows[0]["target"] != "slot:/Folder/BoolSch/schedule/week/monday/day/day0" {
		t.Errorf("rows = %v", found["rows"])
	}
	if found["target"] != Folder+"/BoolSch" || found["user"] != "admin" || found["since"] == nil {
		t.Errorf("the read is not named: %v", found)
	}
	vaLimits(t, found)
	reqs := vaRequests(sv)
	if len(reqs) != 1 {
		t.Fatalf("audit requests = %q, want one", reqs)
	}
	for _, want := range []string{"/" + StationName + "/AuditHistory?start=", "userName = 'admin'", "/Folder/BoolSch",
		"order by timestamp desc"} {
		if !strings.Contains(reqs[0], want) {
			t.Errorf("request lacks %q: %s", want, reqs[0])
		}
	}
}

func TestVerifyAuditOfAnEmptyHistoryIsAnEmptyListAndTheLimits(t *testing.T) {
	t.Parallel()
	r, _ := vaRig(t, boxstation.OrdRoute{Needle: vaNeedle,
		Body: []byte("Timestamp,Operation,Target,Slot,Old,New,User\n")})
	out := r.Srv.RunWrite("n4_set_schedule", vaArgs())
	found := vaFound(t, out)
	if got := jsonOf(t, found["rows"]); got != "[]" || found["row_count"] != float64(0) {
		t.Errorf("rows %s, row_count %v", got, found["row_count"])
	}
	vaLimits(t, found)
}

func TestVerifyAuditIsBoundedByAuditLimit(t *testing.T) {
	t.Parallel()
	r, _ := vaRig(t, boxstation.OrdRoute{Needle: vaNeedle, Body: []byte(vaRows)})
	a := vaArgs()
	a["audit_limit"] = 1
	found := vaFound(t, r.Srv.RunWrite("n4_set_schedule", a))
	if found["row_count"] != float64(1) || found["truncated"] != true {
		t.Errorf("row_count %v, truncated %v", found["row_count"], found["truncated"])
	}
}

func TestVerifyAuditThatCannotBeReadIsNullWithANoteAndNeverFailsTheWrite(t *testing.T) {
	t.Parallel()
	r, _ := vaRig(t) // no route: the station answers 404
	out := r.Srv.RunWrite("n4_set_schedule", vaArgs())
	if out["verdict"] != "verified" {
		t.Fatalf("the write failed with the audit: %v", out["verdict"])
	}
	if v, has := out["audit_found"]; !has || v != nil {
		t.Errorf("audit_found = %v (present %v), want null", v, has)
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "verify_audit") ||
		!strings.Contains(notes, "could not be read") || !strings.Contains(notes, "the write is not affected") {
		t.Errorf("notes = %s", notes)
	}
}

func TestVerifyAuditWithoutTheArgumentLeavesTheReplyAndTheStationUntouched(t *testing.T) {
	t.Parallel()
	r, sv := vaRig(t, boxstation.OrdRoute{Needle: vaNeedle, Body: []byte(vaRows)})
	out := r.Srv.RunWrite("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	if _, has := out["audit_found"]; has || out["verdict"] != "verified" {
		t.Errorf("audit_found present %v, verdict %v", has, out["verdict"])
	}
	if reqs := vaRequests(sv); len(reqs) != 0 {
		t.Errorf("audit requests = %q", reqs)
	}
}

func TestVerifyAuditFalseReadsNothing(t *testing.T) {
	t.Parallel()
	r, sv := vaRig(t)
	a := vaArgs()
	a["verify_audit"] = false
	out := r.Srv.RunWrite("n4_set_schedule", a)
	if _, has := out["audit_found"]; has || len(vaRequests(sv)) != 0 {
		t.Errorf("audit_found %v, requests %q", out["audit_found"], vaRequests(sv))
	}
}

func TestVerifyAuditDryRunReadsNothingAndSaysItWillRead(t *testing.T) {
	t.Parallel()
	r, sv := vaRig(t, boxstation.OrdRoute{Needle: vaNeedle, Body: []byte(vaRows)})
	dry := r.Srv.OK("n4_set_schedule", vaArgs())
	if len(vaRequests(sv)) != 0 {
		t.Errorf("the dry run read the audit: %q", vaRequests(sv))
	}
	if _, has := dry["audit_found"]; has {
		t.Errorf("the dry run carries audit_found")
	}
	if notes := jsonOf(t, dry["plan"]); !strings.Contains(notes, "verify_audit") {
		t.Errorf("the plan does not say the audit will be read: %s", notes)
	}
}

// The schema refuses a malformed argument before any tool runs: nothing is planned, read or sent.
func TestVerifyAuditArgumentsOfTheWrongShapeAreRefusedBeforeAnythingIsRead(t *testing.T) {
	t.Parallel()
	r, sv := vaRig(t)
	for name, change := range map[string]Args{
		"verify_audit not a boolean": {"verify_audit": "yes"},
		"audit_limit 0":              {"audit_limit": 0},
		"audit_limit 1001":           {"audit_limit": 1001},
		"audit_limit text":           {"audit_limit": "x"},
		"audit_limit fractional":     {"audit_limit": 1.5},
	} {
		a := vaArgs()
		for k, v := range change {
			a[k] = v
		}
		if code := r.Srv.CallError("n4_set_schedule", a); code != -32602 {
			t.Errorf("%s: error code %d, want -32602", name, code)
		}
	}
	if len(ordRequests(sv)) != 0 {
		t.Errorf("a refused call read the station: %q", ordRequests(sv))
	}
}
