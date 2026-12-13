package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads and the flags of n4_history_import_audit.

const (
	hiaStationType = "niagaraDriver:NiagaraStation"
	hiaNoClock     = "the station's clock could not be read (%s): the age of a last success and overdue are not given, never read against this machine's clock"
	hiaNoStations  = "the stations could not be read (%s): station_down is null"
)

// hiaRun is one audit.
type hiaRun struct {
	t      *Tools
	maxAge time.Duration
	limit  int
	now    time.Time
	notes  []any
	items  []*pyjson.Object
	flags  map[string]int
}

// clock is the station's own time, zero with a note when it cannot be read.
func (r *hiaRun) clock() (time.Time, error) {
	now, why, err := r.t.stationNow()
	if err != nil {
		return time.Time{}, err
	}
	if why != "" {
		r.notes = append(r.notes, fmt.Sprintf(hiaNoClock, why))
	}
	return now, nil
}

// read is the imports view: its count and the first limit imports, or not_checked with the reason.
func (r *hiaRun) read(scope string) (*pyjson.Object, error) {
	rows, cut, err := r.t.typedRows(scope, hiaImportType, append([]string{"slotPath"}, hiaSlots...)...)
	if err != nil {
		section, fatal := r.t.failed(err)
		if fatal != nil {
			return nil, fatal
		}
		return obj("status", notChecked, "reason", lookup(section, "reason"), "count", nil, "items", []any{}), nil
	}
	down, err := r.stationsDown(scope)
	if err != nil {
		return nil, err
	}
	r.flags = map[string]int{"never_succeeded": 0, "failed_last": 0, "station_down": 0, "overdue": 0}
	for _, row := range rows {
		r.items = append(r.items, r.item(row, down))
	}
	sortFlagged(r.items)
	return itemGroup(r.items, r.limit, cut), nil
}

// stationsDown maps the path of each NiagaraStation to whether it is down now; nil with a note when unread.
func (r *hiaRun) stationsDown(scope string) (map[string]bool, error) {
	rows, _, err := r.t.typedRows(scope, hiaStationType, "slotPath", "status.bits")
	if err != nil {
		section, fatal := r.t.failed(err)
		if fatal != nil {
			return nil, fatal
		}
		r.notes = append(r.notes, fmt.Sprintf(hiaNoStations, lookup(section, "reason")))
		return nil, nil
	}
	down := map[string]bool{}
	for _, row := range rows {
		isDown := false
		for _, f := range statusFlags(cellText(row, "status.bits")) {
			isDown = isDown || f == "down"
		}
		down[cellText(row, "slotPath")] = isDown
	}
	return down, nil
}

// item is one import with its flags.
func (r *hiaRun) item(row *pyjson.Object, down map[string]bool) *pyjson.Object {
	path := cellText(row, "slotPath")
	success, failure := bql.IsoOrNull(cellText(row, "lastSuccess.encodeToString")), bql.IsoOrNull(cellText(row, "lastFailure.encodeToString"))
	enabled := enabledCell(cellText(row, "enabled"))
	flags, age := []any{}, any(nil)
	count := func(flag string) { flags = append(flags, flag); r.flags[flag]++ }
	var okAt, failAt time.Time
	if s, isText := success.(string); isText {
		okAt, _ = bql.ParseAbsTime(s)
	}
	if s, isText := failure.(string); isText {
		failAt, _ = bql.ParseAbsTime(s)
	}
	if success == nil {
		count("never_succeeded")
	} else if !r.now.IsZero() && !okAt.IsZero() {
		d := r.now.Sub(okAt).Truncate(time.Second)
		age = d.String()
		if r.maxAge > 0 && d > r.maxAge && enabled != false {
			count("overdue")
		}
	}
	if !failAt.IsZero() && (okAt.IsZero() || failAt.After(okAt)) {
		count("failed_last")
	}
	owner, stationDown := ownerOf(down, path), any(nil)
	if owner != "" {
		stationDown = down[owner]
		if down[owner] {
			count("station_down")
		}
	}
	return obj("ord", "station:|"+path, "enabled", enabled, "status", strs(statusFlags(cellText(row, "status.bits"))),
		"state", nilIfEmpty(cellText(row, "state")), "trigger", nilIfEmpty(strings.TrimSpace(cellText(row, "executionTime"))),
		"last_attempt", bql.IsoOrNull(cellText(row, "lastAttempt.encodeToString")), "last_success", success, "last_failure", failure,
		"fault_cause", nilIfEmpty(cellText(row, "faultCause")), "age_of_last_success", age,
		"station", ownerORD(owner), "station_down", stationDown, "flags", flags)
}

// counts is flag_counts: how many imports carry each flag.
func (r *hiaRun) counts() *pyjson.Object {
	out := pyjson.NewObject()
	for _, name := range []string{"never_succeeded", "failed_last", "station_down", "overdue"} {
		out.Set(name, r.flags[name])
	}
	return out
}

// ownerORD is the owning station's path as an ORD, nil when no station owns the import.
func ownerORD(path string) any {
	if path == "" {
		return nil
	}
	return "station:|" + path
}
