package readtools_test

// n4_job_leftovers (#1318): the jobs the JobService still holds and the discovery jobs that hold a
// large result set, from one load of Services/JobService on a fake station. Read-only.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const (
	jobsOrd      = "station:|slot:/Services/JobService"
	jobsSysOrd   = "station:|slot:/Services/PlatformServices/SystemService"
	jobsNow      = "2026-11-15T12:00:00.000-06:00"
	jobsOld      = "2026-11-15T11:00:00.000-06:00" // an hour ago
	jobsRecent   = "2026-11-15T11:55:00.000-06:00" // five minutes ago
	jobSaveType  = "baja:StationSaveJob"
	jobFindType  = "bacnet:BacnetDiscoverDevicesJob"
	jobOtherType = "baja:Component"
)

// jobEntries are the nodes of one job: its type, state, end time and children results.
func jobEntries(name, typ, state, end string, children int) [][]any {
	out := [][]any{{name, "t", typ, "h", "h-" + name}, {name + "/jobState", "v", state}}
	if end != "" {
		out = append(out, []any{name + "/endTime", "v", end})
	}
	for i := 0; i < children; i++ {
		out = append(out, []any{fmt.Sprintf("%s/dev%d", name, i), "t", "bacnet:BacnetDevice", "h", fmt.Sprintf("h-%s-%d", name, i)})
	}
	return out
}

// jobsRig connects a station whose JobService holds the given nodes and whose clock reads jobsNow
// (clock "" leaves the SystemService out).
func jobsRig(t *testing.T, clock string, jobs ...[][]any) *readtoolstest.Server {
	t.Helper()
	st := readtoolstest.NewStation()
	s := readtoolstest.NewServer(st, session.Config{})
	s.Connect(t)
	entries := [][]any{{"", "h", "h-jobs"}}
	for _, j := range jobs {
		entries = append(entries, j...)
	}
	st.Trees = map[string]*pyjson.Object{jobsOrd: nodes(entries...)}
	if clock != "" {
		st.Trees[jobsSysOrd] = nodes([]any{"", "h", "h-sys"}, []any{"systemTime", "t", "baja:AbsTime", "v", clock})
	}
	return s
}

func jobsOf(out *pyjson.Object) *pyjson.Object { return get(out, "jobs").(*pyjson.Object) }

func TestJobLeftoversCountsByTypeAndSplitsFinishedJobsByAge(t *testing.T) {
	var jobs [][][]any
	for i := 0; i < 5; i++ { // five finished jobs of one type: three an hour old, two five minutes old
		end := jobsOld
		if i >= 3 {
			end = jobsRecent
		}
		jobs = append(jobs, jobEntries(fmt.Sprintf("StationSaveJob%d", i), jobSaveType, "success", end, 0))
	}
	jobs = append(jobs, jobEntries("Other", jobOtherType, "failed", jobsOld, 0),
		jobEntries("Other1", jobOtherType, "running", "", 0))
	s := jobsRig(t, jobsNow, jobs...)
	out := callOK(t, s, "n4_job_leftovers")
	j := jobsOf(out)
	if got := marshal(t, get(j, "count")); got != "7" {
		t.Errorf("count %s", got)
	}
	if got, want := marshal(t, get(j, "count_by_type")), `{"baja:StationSaveJob": 5, "baja:Component": 2}`; got != want {
		t.Errorf("count_by_type %s, want %s", got, want)
	}
	if got := marshal(t, get(j, "finished")) + " " + marshal(t, get(j, "finished_older_than_10min")); got != "6 4" {
		t.Errorf("finished / older = %s", got)
	}
	want := `{"baja:StationSaveJob": {"finished": 5, "older_than_10min": 3}, "baja:Component": {"finished": 1, "older_than_10min": 1}}`
	if got := marshal(t, get(j, "finished_by_type")); got != want {
		t.Errorf("finished_by_type %s, want %s", got, want)
	}
	if note, _ := get(out, "sweep_note").(string); !strings.Contains(note, "only when a new job is submitted") {
		t.Errorf("sweep_note %q", note)
	}
	if len(s.Station.OrdRequests) != 0 || get(out, "truncated") != false {
		t.Errorf("ord requests %v, truncated %v", s.Station.OrdRequests, get(out, "truncated"))
	}
}

func TestJobLeftoversPutsTheLargestDiscoveryJobFirstAndWarnsAtTheLimit(t *testing.T) {
	s := jobsRig(t, jobsNow, jobEntries("StationSaveJob", jobSaveType, "success", jobsOld, 0),
		jobEntries("BacnetDiscoverDevicesJob", jobFindType, "success", jobsRecent, 3000),
		jobEntries("BacnetDiscoverDevicesJob1", jobFindType, "success", jobsRecent, 10))
	out := callOK(t, s, "n4_job_leftovers", "children_limit", pyjson.IntLiteral("1000"))
	largest := get(jobsOf(out), "largest").([]any)
	first := largest[0].(*pyjson.Object)
	if get(first, "name") != "BacnetDiscoverDevicesJob" || marshal(t, get(first, "children")) != "3000" || get(first, "type") != jobFindType {
		t.Errorf("largest[0] = %s", pyjson.Repr(first))
	}
	if len(largest) != 2 { // a job with no child is not listed
		t.Errorf("largest has %d entries: %s", len(largest), pyjson.Repr(get(jobsOf(out), "largest")))
	}
	warnings := get(out, "warnings").([]any)
	if len(warnings) != 1 || !strings.Contains(warnings[0].(string), "BacnetDiscoverDevicesJob") ||
		!strings.Contains(warnings[0].(string), "3000") || !strings.Contains(warnings[0].(string), "1000") {
		t.Errorf("warnings %s", marshal(t, get(out, "warnings")))
	}
	out = callOK(t, s, "n4_job_leftovers", "children_limit", pyjson.IntLiteral("3000"))
	if got := marshal(t, get(out, "warnings")); got != "[]" { // at the limit: not above it
		t.Errorf("warnings at 3000: %s", got)
	}
}

func TestJobLeftoversOfAnEmptyJobServiceAreZeros(t *testing.T) {
	out := callOK(t, jobsRig(t, jobsNow), "n4_job_leftovers")
	j := jobsOf(out)
	for k, want := range map[string]string{"count": "0", "count_by_type": "{}", "finished": "0",
		"finished_older_than_10min": "0", "finished_by_type": "{}", "largest": "[]"} {
		if got := marshal(t, get(j, k)); got != want {
			t.Errorf("%s = %s, want %s", k, got, want)
		}
	}
	if got := marshal(t, get(out, "warnings")); got != "[]" {
		t.Errorf("warnings %s", got)
	}
}

func TestJobLeftoversLeavesTheAgeNullWithANoteWhenTheStationClockIsUnread(t *testing.T) {
	s := jobsRig(t, "", jobEntries("StationSaveJob", jobSaveType, "success", jobsOld, 0))
	out := callOK(t, s, "n4_job_leftovers")
	j := jobsOf(out)
	if get(j, "finished_older_than_10min") != nil || marshal(t, get(j, "finished")) != "1" {
		t.Errorf("jobs %s", pyjson.Repr(j))
	}
	if note, _ := get(out, "age_note").(string); !strings.Contains(note, "station time") {
		t.Errorf("age_note %q", note)
	}
}

func TestJobLeftoversCutsTheListAtMaxJobsAndSaysSo(t *testing.T) {
	var jobs [][][]any
	for i := 0; i < 5; i++ {
		jobs = append(jobs, jobEntries(fmt.Sprintf("J%d", i), jobSaveType, "success", jobsOld, 0))
	}
	out := callOK(t, jobsRig(t, jobsNow, jobs...), "n4_job_leftovers", "max_jobs", pyjson.IntLiteral("3"))
	if marshal(t, get(jobsOf(out), "count")) != "3" || get(out, "truncated") != true {
		t.Errorf("count %s, truncated %v", marshal(t, get(jobsOf(out), "count")), get(out, "truncated"))
	}
	if note, _ := get(out, "truncated_note").(string); !strings.Contains(note, "3 of 5") {
		t.Errorf("truncated_note %q", note)
	}
}

func TestJobLeftoversRefusesAChildrenLimitBelowOne(t *testing.T) {
	rpcError(t, jobsRig(t, jobsNow), "n4_job_leftovers", "children_limit", pyjson.IntLiteral("0"))
}
