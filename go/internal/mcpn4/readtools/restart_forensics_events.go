package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const rfEventWhere = "(operation = 'Startup' or operation = 'Shutdown')"

// rfEvents is the Startup and Shutdown events of SecurityHistory (4.15 only): decision is verdictClean
// when a Shutdown precedes the newest Startup, verdictUnclean when a Startup does, "" when the events do not decide.
type rfEvents struct {
	section  *pyjson.Object
	decision string
	evidence []string
}

func (t *Tools) rfEvents(version string, timeout int) (*rfEvents, error) {
	if !versionMatches(version, "4.15") {
		return &rfEvents{section: notCheckedSection(fmt.Sprintf("the Startup and Shutdown audit events are known from 4.15.6.20 only and absent "+
			"from 4.14.0.162; this station is %s", nonEmpty(version, "of an unknown version")))}, nil
	}
	id, err := bql.ResolveHistoryId(bql.SecurityHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	ord, err := bql.ComposeFilteredHistoryOrd(id, "", bql.SecurityRecordsQuery, rfEventWhere, bql.AuditOrder)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	columns, raw, _, _, err := t.fetchHistory(ord, rfEventLimit, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, securityFields)
	}
	if err != nil {
		section, err := t.failed(err)
		return &rfEvents{section: section}, err
	}
	ev := &rfEvents{}
	records := []any{}
	for _, row := range rows {
		records = append(records, obj("timestamp", cellText(row, "timestamp"), "operation", cellText(row, "operation")))
	}
	ev.section = obj("status", spyOK, "records", records)
	if len(rows) == 0 {
		ev.section.Set("note", "SecurityHistory holds no Startup or Shutdown event: it keeps 500 records and rolls, so the events of the last boot may "+
			"have rolled out (every login is a record); the other clues decide")
		return ev, nil
	}
	if cellText(rows[0], "operation") != "Startup" {
		ev.section.Set("note", "the newest event is not a Startup: the pair cannot be read, so the other clues decide")
		return ev, nil
	}
	start := "Startup at " + cellText(rows[0], "timestamp")
	switch {
	case len(rows) == 1:
		ev.section.Set("note", "no event before the newest Startup is held (the history may have rolled), so the pair cannot be read")
	case cellText(rows[1], "operation") == "Shutdown":
		ev.decision, ev.evidence = verdictClean, []string{fmt.Sprintf("%s follows Shutdown at %s", start, cellText(rows[1], "timestamp"))}
	default:
		ev.decision, ev.evidence = verdictUnclean, []string{fmt.Sprintf("%s has no Shutdown before it: the event before it is Startup at %s",
			start, cellText(rows[1], "timestamp"))}
	}
	return ev, nil
}

func nonEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
