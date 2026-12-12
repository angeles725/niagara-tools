package readtools

import (
	"errors"
	"strings"
	"testing"
)

// probeKind tells a trend history from one a service writes by the status of its newest record: only the
// trend records (BTrendRecord) have a status, written as {ok}; the log, audit and batch job records have none.
func TestProbeKindReadsTheStatusOfTheNewestRecord(t *testing.T) {
	for _, c := range []struct {
		status string
		kind   recordKind
		note   string
	}{
		{"{ok}", kindTrend, ""},
		{"{down,stale}", kindTrend, ""},
		{"NULL", kindService, ""},
		{"null", kindService, ""},
		{"", kindService, ""},
		{"running", kindUnknown, "record type"},
	} {
		kind, note := probeKind(c.status)
		if kind != c.kind || (c.note == "") != (note == "") || !strings.Contains(note, c.note) {
			t.Errorf("probeKind(%q) = %v, %q; want %v, note with %q", c.status, kind, note, c.kind, c.note)
		}
	}
}

// A station error that names the status column as unknown is a history without one; any other error says
// nothing about the record type.
func TestProbeErrorKindOnlyTrustsAnErrorNamingTheStatusColumn(t *testing.T) {
	for _, c := range []struct {
		err  string
		kind recordKind
	}{
		{"HTTP 400: unknown column status", kindService},
		{"no such property: Status", kindService},
		{"HTTP 404 from station", kindUnknown},
		{"read timed out", kindUnknown},
		{"HTTP 400: unknown column value", kindUnknown},
	} {
		kind, note := probeErrorKind(errors.New(c.err))
		if kind != c.kind || (kind == kindUnknown && !strings.Contains(note, "record type")) {
			t.Errorf("probeErrorKind(%q) = %v, %q; want %v", c.err, kind, note, c.kind)
		}
	}
}
