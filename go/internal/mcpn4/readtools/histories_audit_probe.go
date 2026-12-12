package readtools

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// What the last-record read of an orphan candidate says about its record type (#1295). The local history
// page does not give the type, and the History space gives no way to read it; a trend record is the only
// kind with a status, so the status of the newest record decides. A history the read cannot decide for
// stays orphaned, with the reason in read_note.

type recordKind int

const (
	kindUnknown recordKind = iota // cannot be told: stays orphaned
	kindTrend                     // a record type an extension writes
	kindService                   // written by a service or module, never adopted by an extension
)

var (
	// statusCellRe is a BStatus as the station writes it: {ok}, {down,stale}.
	statusCellRe = regexp.MustCompile(`^\{.*\}$`)
	// noStatusErrRe is a station error that says the status column is unknown (text not yet seen live).
	noStatusErrRe = regexp.MustCompile(`(?i)\bstatus\b.*(unknown|no such|not found|cannot|invalid|unresolved|missing)|` +
		`(unknown|no such|not found|cannot|invalid|unresolved|missing).*\bstatus\b`)
)

// probeKind is the kind of history whose newest record has the status cell status, and a note when it
// cannot be told.
func probeKind(status string) (recordKind, string) {
	switch s := strings.TrimSpace(status); {
	case statusCellRe.MatchString(s):
		return kindTrend, ""
	case s == "" || strings.EqualFold(s, "null"):
		return kindService, ""
	default:
		return kindUnknown, fmt.Sprintf(haKindStatus, s)
	}
}

// probeErrorKind is the kind of history whose read failed with err: a service history only when the
// station says the status column is unknown, otherwise nothing is known.
func probeErrorKind(err error) (recordKind, string) {
	if noStatusErrRe.MatchString(err.Error()) {
		return kindService, ""
	}
	return kindUnknown, fmt.Sprintf(haKindFailed, err.Error())
}

// probeHistory reads the newest record of history id: its time (nil when none or null), the kind of
// history and, when the kind cannot be told, the note saying why.
func (t *Tools) probeHistory(id string, timeout int) (any, recordKind, string) {
	ord, err := bql.ComposeHistoryOrd(id, "", bql.HistoryProbeQuery)
	if err != nil {
		return nil, kindUnknown, err.Error()
	}
	columns, rows, _, _, err := t.fetchHistory(ord, 1, timeout)
	if err != nil {
		kind, note := probeErrorKind(err)
		return nil, kind, note
	}
	if len(rows) == 0 || len(columns) < 3 {
		return nil, kindUnknown, haKindEmpty
	}
	cell := func(i int) string { v, _ := rows[0].Get(columns[i]); return strings.TrimSpace(pyjson.Str(v)) }
	kind, note := probeKind(cell(2))
	return bql.IsoOrNull(cell(0)), kind, note
}
