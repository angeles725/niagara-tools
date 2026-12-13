package readtools

import (
	"fmt"
	"math"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_health_diff: the numbers that differ between two health snapshots, each with both values and
// the difference. It reports numbers, never a verdict: no source gives a threshold. A counter
// that only grows is marked, and a restart between the snapshots is said, because cumulative
// values then start again. A number read on one side only is listed as not read, never as a
// change to zero.

const (
	healthRestartNote = "the station's uptime went down between the two snapshots, so it restarted: every cumulative value (marked cumulative) started again, and a change in it is not growth"
	healthNoUptime    = "a restart cannot be told: the station's uptime was not read in %s; cumulative values (marked cumulative) may have started again"
)

// loadHealthSnap reads the health snapshot called name.
func (t *Tools) loadHealthSnap(name string) (*healthSnap, error) {
	o, err := t.loadSnapshotFile(name, healthSnapshotFormat, "n4_health_snapshot")
	if err != nil {
		return nil, err
	}
	s := &healthSnap{name: name, values: newHealthValues(), notRead: []any{}}
	s.station, _ = lookup(o, "station").(string)
	s.takenAt, _ = lookup(o, "taken_at").(string)
	s.stationTime, _ = lookup(o, "station_time").(string)
	if n, ok := lookup(o, "uptime_s").(pyjson.Number); ok {
		if f, err := n.Float64(); err == nil {
			s.uptime = &f
		}
	}
	if values, ok := lookup(o, "values").(*pyjson.Object); ok {
		for _, k := range values.Keys() {
			v, _ := values.Get(k)
			s.values.addNumbers(k, v)
		}
	}
	if list, ok := lookup(o, "not_read").([]any); ok {
		s.notRead = list
	}
	return s, nil
}

func (s *healthSnap) side() *pyjson.Object {
	var up any
	if s.uptime != nil {
		up = *s.uptime
	}
	return obj("name", s.name, "station", s.station, "taken_at", s.takenAt, "station_time", nilIfEmpty(s.stationTime),
		"uptime_s", up, "values", len(s.values.keys))
}

// HealthDiff is n4_health_diff: before against after, both snapshots n4_health_snapshot wrote.
func (t *Tools) HealthDiff(args *pyjson.Object) (*pyjson.Object, error) {
	before, err := t.loadHealthSnap(strArg(args, "before", ""))
	if err != nil {
		return nil, err
	}
	after, err := t.loadHealthSnap(strArg(args, "after", ""))
	if err != nil {
		return nil, err
	}
	out := obj("before", before.side(), "after", after.side())
	switch {
	case before.uptime == nil || after.uptime == nil:
		name := before.name
		if before.uptime != nil {
			name = after.name
		}
		out.Set("station_restarted", nil)
		out.Set("restart_note", fmt.Sprintf(healthNoUptime, name))
	case *after.uptime < *before.uptime:
		out.Set("station_restarted", true)
		out.Set("restart_note", healthRestartNote)
	default:
		out.Set("station_restarted", false)
	}
	changed, notRead, unchanged := []any{}, []any{}, 0
	for _, k := range before.values.keys {
		b, a := before.values.by[k], after.values.by[k]
		if _, ok := after.values.by[k]; !ok {
			notRead = append(notRead, obj("key", k, "read_in", "before", "value", b.json()))
		} else if a.f == b.f {
			unchanged++
		} else {
			changed = append(changed, obj("key", k, "before", b.json(), "after", a.json(), "difference", healthDifference(b, a),
				"cumulative", isCumulative(k)))
		}
	}
	for _, k := range after.values.keys {
		if _, ok := before.values.by[k]; !ok {
			notRead = append(notRead, obj("key", k, "read_in", "after", "value", after.values.by[k].json()))
		}
	}
	out.Set("changed", changed)
	out.Set("not_read", notRead)
	out.Set("counts", obj("changed", len(changed), "unchanged", unchanged, "not_read", len(notRead)))
	if before.station != after.station {
		out.Set("notes", []any{fmt.Sprintf("the snapshots come from different stations (%s, %s)", before.station, after.station)})
	}
	t.recordRead("n4_health_diff", "before", args, len(changed))
	return out, nil
}

// healthDifference is after minus before: a whole number when both are, else a float rounded to
// nine decimals so that 0.08 - 0.0525 reads 0.0275.
func healthDifference(before, after healthValue) any {
	if before.whole && after.whole {
		return int64(after.f - before.f)
	}
	return math.Round((after.f-before.f)*1e9) / 1e9
}
