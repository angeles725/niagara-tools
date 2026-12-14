package readtools

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_job_leftovers (#1318): the jobs the JobService still holds, finished ones by type and age, and
// the discovery jobs that hold a large result set. A finished job stays in the heap as a child of
// the JobService until a later submit sweeps it: only when more than 3 jobs of its type exist and
// the oldest finished at least 10 minutes ago (baja ServiceManager.java:37-38, :383-423,
// BJobService.java:92-94; the same constants in 4.15.6.20). One load of Services/JobService, two
// levels deep (a job's slots and its children), and one load of the SystemService for the station's
// time. Read-only: it reports, never deletes or cancels.

const (
	jobsServiceOrd    = "station:|slot:/Services/JobService"
	jobsDefaultMax    = 200  // jobs counted
	jobsDefaultLimit  = 1000 // children of a discovery job that raise the warning
	jobsLargestShown  = 5
	jobsSweepAge      = 10 * time.Minute
	jobsDiscoveryHint = "discover"
)

const (
	jobsSweepNote = "the station removes a finished job only when a new job is submitted, and then only when more than 3 jobs of its " +
		"type exist and the oldest finished at least 10 minutes ago: a quiet station keeps its finished jobs, and the children " +
		"of a discovery job, in the heap until the next submit (baja ServiceManager sweep; read from the code, not run on a station)"
	jobsAgeNote   = "the station time could not be read (%s): finished_older_than_10min is null"
	jobsNoEnd     = "%d finished job(s) have no end time the tool can read: counted as finished, in neither age group"
	jobsCutNote   = "%d of %d jobs read (max_jobs): counts and largest cover those only"
	jobsLargeWarn = "discovery job %s (%s) holds %d children, above %d: each is a component in the station heap until the job is swept"
	jobsLoadNote  = "one load of Services/JobService two levels deep: the children of every job are part of that reply"
)

// jobRow is one job read from the load.
type jobRow struct {
	name, typ, state string
	finished         bool
	end              *time.Time
	children         int
}

// JobLeftovers is n4_job_leftovers.
func (t *Tools) JobLeftovers(args *pyjson.Object) (*pyjson.Object, error) {
	limit, maxJobs := intArg(args, "children_limit", jobsDefaultLimit), intArg(args, "max_jobs", jobsDefaultMax)
	nodes, _, err := t.timedLoad(jobsServiceOrd, 2)
	if err != nil {
		return nil, err
	}
	kids := box.Children(nodes, "")
	var rows []jobRow
	total := 0
	for _, name := range kids.Keys() {
		if yes, _ := isComponent(box.Node(kids, name)); !yes {
			continue
		}
		if total++; total <= maxJobs {
			rows = append(rows, readJob(nodes, name))
		}
	}
	now, clockErr, err := t.jobsStationTime()
	if err != nil {
		return nil, err
	}
	out := obj("jobs", jobsSummary(rows, now), "children_limit", limit)
	warnings, notes := jobWarnings(rows, limit), []string{jobsLoadNote}
	if clockErr != "" {
		out.Set("age_note", fmt.Sprintf(jobsAgeNote, clockErr))
	} else if n := unreadEnd(rows); n > 0 {
		out.Set("age_note", fmt.Sprintf(jobsNoEnd, n))
	}
	out.Set("truncated", total > len(rows))
	if total > len(rows) {
		out.Set("truncated_note", fmt.Sprintf(jobsCutNote, len(rows), total))
	}
	out.Set("warnings", strs(warnings))
	out.Set("sweep_note", jobsSweepNote)
	out.Set("notes", strs(notes))
	t.recordRead("n4_job_leftovers", "", args, len(rows))
	return out, nil
}

// readJob is the job at name: its type, state, end time and component children.
func readJob(nodes *pyjson.Object, name string) jobRow {
	typ, _ := box.Node(nodes, name).Get("t")
	job := jobRow{name: name, typ: pyjson.Str(typ), state: strings.ToLower(nodeText(nodes, name+"/jobState"))}
	job.finished = job.state == "success" || job.state == "failed" || job.state == "canceled"
	if at, err := time.Parse(time.RFC3339Nano, nodeText(nodes, name+"/endTime")); err == nil {
		job.end = &at
	}
	sub := box.Children(nodes, name)
	for _, k := range sub.Keys() {
		if yes, _ := isComponent(box.Node(sub, k)); yes {
			job.children++
		}
	}
	return job
}

// jobsStationTime is the station's time from the SystemService, or why it is unknown (or failsCall's error).
func (t *Tools) jobsStationTime() (time.Time, string, error) {
	nodes, _, err := t.timedLoad(systemServiceOrd, 1)
	if err != nil {
		return time.Time{}, err.Error(), callFailure(err)
	}
	at, perr := time.Parse(time.RFC3339Nano, nodeText(nodes, systemTimeSlot))
	if perr != nil {
		return time.Time{}, "the SystemService gave no whole systemTime", nil
	}
	return at, "", nil
}

// jobsSummary is the jobs item: counts by type, the finished ones and how many are older than the
// sweep age (null without the station time), and the jobs with the most children.
func jobsSummary(rows []jobRow, now time.Time) *pyjson.Object {
	byType, finished := pyjson.NewObject(), pyjson.NewObject()
	done, older := 0, 0
	for _, r := range rows {
		byType.Set(r.typ, 1+intOf(byType, r.typ))
		if !r.finished {
			continue
		}
		done++
		old := !now.IsZero() && r.end != nil && now.Sub(*r.end) >= jobsSweepAge
		if old {
			older++
		}
		entry, _ := finished.Get(r.typ)
		if entry == nil {
			entry = obj("finished", 0, "older_than_10min", 0)
			finished.Set(r.typ, entry)
		}
		e := entry.(*pyjson.Object)
		e.Set("finished", 1+intOf(e, "finished"))
		if old {
			e.Set("older_than_10min", 1+intOf(e, "older_than_10min"))
		}
	}
	var olderItem any = older
	if now.IsZero() {
		olderItem = nil
	}
	return obj("count", len(rows), "count_by_type", byType, "finished", done, "finished_older_than_10min", olderItem,
		"finished_by_type", finished, "largest", jobsLargest(rows))
}

// intOf is the whole number at key of o, 0 when absent.
func intOf(o *pyjson.Object, key string) int {
	n, _ := lookup(o, key).(int)
	return n
}

// jobsLargest is the jobs with children, most children first, at most jobsLargestShown.
func jobsLargest(rows []jobRow) []any {
	var with []jobRow
	for _, r := range rows {
		if r.children > 0 {
			with = append(with, r)
		}
	}
	sort.SliceStable(with, func(i, j int) bool { return with[i].children > with[j].children })
	out := []any{}
	for _, r := range with[:min(len(with), jobsLargestShown)] {
		out = append(out, obj("name", r.name, "type", r.typ, "state", nilIfEmpty(r.state), "children", r.children,
			"discovery", isDiscovery(r.typ)))
	}
	return out
}

func isDiscovery(typ string) bool { return strings.Contains(strings.ToLower(typ), jobsDiscoveryHint) }

// jobWarnings are the discovery jobs holding more children than limit.
func jobWarnings(rows []jobRow, limit int) []string {
	warnings := []string{}
	for _, r := range rows {
		if isDiscovery(r.typ) && r.children > limit {
			warnings = append(warnings, fmt.Sprintf(jobsLargeWarn, r.name, r.typ, r.children, limit))
		}
	}
	return warnings
}

// unreadEnd counts finished jobs whose end time is missing or not a time.
func unreadEnd(rows []jobRow) int {
	n := 0
	for _, r := range rows {
		if r.finished && r.end == nil {
			n++
		}
	}
	return n
}
