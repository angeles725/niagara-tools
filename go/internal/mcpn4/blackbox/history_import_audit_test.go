package blackbox

// n4_history_import_audit (#1225): the NiagaraNetwork history imports with the age of their last success, and the
// flags never_succeeded, failed_last, station_down and (only when the caller passes max_age) overdue. A trigger that
// fires while the remote station is down is dropped, not retried, so an import can be a day late with no fault.
// Read-only: one BQL for the imports and one for the stations, on the station's own clock.

import (
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	hiaNow     = "2026-12-10T12:00:00.000-06:00"
	hiaImports = "niagaraDriver:NiagaraHistoryImport"
	hiaNet     = "slot:/Drivers/NiagaraNetwork/"
)

func hiaAgo(d time.Duration) string {
	now, _ := time.Parse(time.RFC3339Nano, hiaNow)
	return now.Add(-d).Format("2006-01-02T15:04:05.000-07:00")
}

// hiaRow is one import row: path, enabled, status bits, state, last attempt, last success, last failure, fault cause, trigger.
func hiaRow(path, success, failure string) string {
	return hiaNet + path + ",true,0,Idle," + hiaAgo(time.Hour) + "," + success + "," + failure + ",,Daily 02:00\n"
}

const hiaHeader = "Slot Path,Enabled,Bits,State,Last Attempt,Last Success,Last Failure,Fault Cause,Execution Time\n"

// hiaRig answers an import query with rows ("-": none) and a station query with Remote1 up and Remote2 down (bits 4); a body "" is not routed.
func hiaRig(t *testing.T, rows, stations string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	shxSystemService(r.Station, map[string][2]string{"systemTime": {"baja:AbsTime", hiaNow}})
	var routes []boxstation.OrdRoute
	if rows != "" {
		routes = append(routes, boxstation.OrdRoute{Needle: "from " + hiaImports, Body: []byte(hiaHeader + strings.TrimPrefix(rows, "-"))})
	}
	if stations != "" {
		routes = append(routes, boxstation.OrdRoute{Needle: "from niagaraDriver:NiagaraStation", Body: []byte("Slot Path,Bits\n" + stations)})
	}
	routeOrds(sv, routes...)
	return r, sv
}

const hiaStations = hiaNet + "Remote1,0\n" + hiaNet + "Remote2,4\n"

// hiaMixed has one import for each flag.
func hiaMixed() string {
	return hiaRow("Remote1/Histories/Old30h", hiaAgo(30*time.Hour), "") + hiaRow("Remote1/Histories/Fresh", hiaAgo(time.Hour), "") +
		hiaRow("Remote1/Histories/Never", "", "") + hiaRow("Remote1/Histories/Failed", hiaAgo(2*time.Hour), hiaAgo(time.Hour)) +
		hiaRow("Remote2/Histories/OnDown", hiaAgo(2*time.Hour), "")
}

func hiaRun(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_history_import_audit", args)
}

// hiaFlags is the flags of each import by last path segment.
func hiaFlags(out map[string]any) map[string]string {
	got := map[string]string{}
	for _, it := range objects(out["imports"].(map[string]any)["items"]) {
		var flags []string
		for _, f := range it["flags"].([]any) {
			flags = append(flags, f.(string))
		}
		ord := it["ord"].(string)
		got[ord[strings.LastIndex(ord, "/")+1:]] = strings.Join(flags, ",")
	}
	return got
}

func hiaItem(out map[string]any, name string) map[string]any {
	for _, it := range objects(out["imports"].(map[string]any)["items"]) {
		if strings.HasSuffix(it["ord"].(string), "/"+name) {
			return it
		}
	}
	return nil
}

func TestHistoryImportAuditAnImportThatSucceeded30HoursAgoIsOverdueOnlyWithMaxAge(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, hiaMixed(), hiaStations)
	with := hiaRun(r, Args{"max_age": "26h"})
	if got := hiaFlags(with); got["Old30h"] != "overdue" || got["Fresh"] != "" || got["OnDown"] != "station_down" {
		t.Errorf("flags with max_age = %v", got)
	}
	without := hiaRun(r, nil)
	old := hiaItem(without, "Old30h")
	if hiaFlags(without)["Old30h"] != "" || old["age_of_last_success"] != "30h0m0s" || old["last_success"] != hiaAgo(30*time.Hour) {
		t.Errorf("without max_age: %v", old)
	}
}

func TestHistoryImportAuditFlagsNeverSucceededFailedLastAndStationDown(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, hiaMixed(), hiaStations)
	got := hiaFlags(hiaRun(r, nil))
	if got["Never"] != "never_succeeded" || got["Failed"] != "failed_last" || got["OnDown"] != "station_down" {
		t.Errorf("flags = %v", got)
	}
	if never := hiaItem(hiaRun(r, nil), "Never"); never["last_success"] != nil || never["age_of_last_success"] != nil {
		t.Errorf("never = %v", never)
	}
}

func TestHistoryImportAuditListsTheTriggerAndTheStatusAsTheStationPrintsThem(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, hiaMixed(), hiaStations)
	it := hiaItem(hiaRun(r, nil), "Fresh")
	if it["trigger"] != "Daily 02:00" || it["state"] != "Idle" || it["enabled"] != true || it["station"] != "station:|"+hiaNet+"Remote1" {
		t.Errorf("import = %v", it)
	}
}

func TestHistoryImportAuditAFailedImportQueryIsNotCheckedAndNeverAnEmptyList(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, "", hiaStations)
	imports := hiaRun(r, nil)["imports"].(map[string]any)
	if imports["status"] != "not_checked" || imports["count"] != nil || imports["reason"] == nil {
		t.Errorf("imports = %v", imports)
	}
}

func TestHistoryImportAuditWhenTheStationsCannotBeReadStationDownIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, hiaMixed(), "")
	out := hiaRun(r, nil)
	if it := hiaItem(out, "OnDown"); it["station_down"] != nil || hiaFlags(out)["OnDown"] != "" || len(out["notes"].([]any)) == 0 {
		t.Errorf("OnDown = %v notes %v", it, out["notes"])
	}
}

func TestHistoryImportAuditNoImportsIsCountZeroAndTheCapIsReported(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, "-", hiaStations)
	if c := hiaRun(r, nil)["imports"].(map[string]any); c["status"] != "ok" || c["count"] != 0.0 {
		t.Errorf("no imports = %v", c)
	}
	r, _ = hiaRig(t, hiaMixed(), hiaStations)
	capped := hiaRun(r, Args{"limit": 2})["imports"].(map[string]any)
	if capped["count"] != 5.0 || len(capped["items"].([]any)) != 2 || capped["more"] != true {
		t.Errorf("capped = %v", capped)
	}
}

func TestHistoryImportAuditSaysWhyAnImportCanBeLateWithNoFaultAndIsReadOnly(t *testing.T) {
	t.Parallel()
	r, sv := hiaRig(t, hiaMixed(), hiaStations)
	out := hiaRun(r, nil)
	note, _ := out["note"].(string)
	for _, want := range []string{"dropped", "not retried", "no fault", "execute"} {
		if !strings.Contains(note, want) {
			t.Errorf("note lacks %q: %q", want, note)
		}
	}
	n := 0
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "|bql:") {
			n++
		}
	}
	if n != 2 || out["confirmation_token"] != nil || out["plan"] != nil || len(r.Lines("journal.jsonl")) != 0 {
		t.Errorf("%d queries; reply %v", n, out)
	}
}

func TestHistoryImportAuditRefusesAMaxAgeItCannotRead(t *testing.T) {
	t.Parallel()
	r, _ := hiaRig(t, hiaMixed(), hiaStations)
	if msg := r.Srv.Err("n4_history_import_audit", Args{"max_age": "a day"}); msg == "" || strings.Contains(msg, "unknown tool") {
		t.Errorf("refusal = %q", msg)
	}
}
