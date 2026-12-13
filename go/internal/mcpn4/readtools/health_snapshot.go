package readtools

import (
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_health_snapshot: the numbers n4_station_health reads (system, platform, engine, capacity),
// stored under a name in <state-dir>/snapshots/ with the station name, time and uptime, for
// n4_health_diff to compare with a later one. Read-only toward the station; the one file is on
// this machine, never overwritten.

// healthSnapshotFormat names the layout of a health snapshot file.
const healthSnapshotFormat = "mcp-n4.health-snapshot/v1"

// healthSnap is one health snapshot as stored. uptime is nil when the station did not give it.
type healthSnap struct {
	name, station, takenAt, stationTime string
	uptime                              *float64
	values                              *healthValues
	notRead                             []any // {section, why} of a section that was not read
}

func (s *healthSnap) json() *pyjson.Object {
	values := pyjson.NewObject()
	for _, k := range s.values.keys {
		values.Set(k, s.values.by[k].json())
	}
	var up any
	if s.uptime != nil {
		up = *s.uptime
	}
	return obj("format", healthSnapshotFormat, "name", s.name, "station", s.station, "taken_at", s.takenAt,
		"station_time", nilIfEmpty(s.stationTime), "uptime_s", up, "values", values, "not_read", s.notRead)
}

// HealthSnapshot is n4_health_snapshot.
func (t *Tools) HealthSnapshot(args *pyjson.Object) (*pyjson.Object, error) {
	name := strArg(args, "name", "")
	if !snapshotName.MatchString(name) {
		return nil, toolError("name must be letters, digits, '_' or '-' (up to 80), got %s", pyjson.StrRepr(name))
	}
	timeout := intArg(args, "timeout_s", 60)
	s, err := t.readHealthSnapshot(name, boolArg(args, "platform", true), boolArg(args, "engine", true), timeout)
	if err != nil {
		return nil, err
	}
	path, err := t.saveSnapshotFile(s.name, s.json())
	if err != nil {
		return nil, err
	}
	t.recordRead("n4_health_snapshot", "name", args, len(s.values.keys))
	return healthSnapReply(s, path), nil
}

func healthSnapReply(s *healthSnap, path string) *pyjson.Object {
	sections := pyjson.NewObject()
	for _, k := range s.values.keys {
		section := k[:indexByte(k, '.')]
		n, _ := sections.Get(section)
		count, _ := n.(int)
		sections.Set(section, count+1)
	}
	var up any
	if s.uptime != nil {
		up = *s.uptime
	}
	out := obj("name", s.name, "station", s.station, "taken_at", s.takenAt, "station_time", nilIfEmpty(s.stationTime),
		"uptime_s", up, "values", len(s.values.keys), "sections", sections, "not_read", s.notRead, "file", path)
	if s.uptime == nil {
		out.Set("uptime_note", "the station's uptime was not read (spy sysInfo), so n4_health_diff cannot tell a restart between two snapshots")
	}
	return out
}

func indexByte(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return len(s)
}

// readHealthSnapshot reads the sections now. A section that failed is listed in not_read and has
// no number in the snapshot; only an authentication failure fails the call.
func (t *Tools) readHealthSnapshot(name string, platform, engine bool, timeout int) (*healthSnap, error) {
	s := &healthSnap{name: name, station: t.Ctx.Session.StationName, values: newHealthValues(),
		takenAt: time.Now().UTC().Format(time.RFC3339), notRead: []any{}}
	depth := systemLoadDepth
	if platform {
		depth = systemPlatformDepth
	}
	system, service, err := t.healthSystemAt(depth)
	if err != nil {
		return nil, err
	}
	if why, failed := lookup(system, "error").(string); failed {
		s.notRead = append(s.notRead, obj("section", "system", "why", why))
	} else {
		s.values.addSystem(system)
		s.stationTime, _ = lookup(system, "systemTime").(string)
	}
	if _, secs, known, err := t.runtimeUptime(timeout); err != nil {
		return nil, err
	} else if known {
		s.uptime = &secs
	}
	if err := t.addHealthSections(s, system, service, platform, engine, timeout); err != nil {
		return nil, err
	}
	return s, nil
}
