package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// logSvc is what the read of the LogHistoryService answered.
type logSvc struct {
	reply  *pyjson.Object // the "service" object of the reply
	absent bool           // the read worked and no such component answered
}

// logService reads the service's settings. A failed read leaves them null with a note and the
// history is still read; a read that finds no component says so (absent). note is the notes that
// open the reply's note.
func (t *Tools) logService(timeout int) (logSvc, int, []string, error) {
	svc := logSvc{reply: obj("present", nil, "enabled", nil, "minimum_severity", nil, "slot_path", nil)}
	columns, raw, _, ms, err := t.query(logServiceBase, logServiceQuery, 10, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, logServiceFields)
	}
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return svc, ms, nil, fatal
		}
		svc.reply.Set("note", fmt.Sprintf(logNoteSvcFailed, lookup(section, "error")))
		return svc, ms, []string{fmt.Sprintf(logNoteRetention, logMinDefault), fmt.Sprintf(logNoteSvcFailed, lookup(section, "error"))}, nil
	}
	if len(rows) == 0 {
		svc.reply.Set("present", false)
		svc.absent = true
		return svc, ms, nil, nil
	}
	row := rows[0]
	svc.reply.Set("present", true)
	svc.reply.Set("slot_path", nilIfEmpty(cellText(row, "path")))
	enabled := enabledCell(cellText(row, "enabled"))
	svc.reply.Set("enabled", enabled)
	retention := logMinDefault
	if level, ok := logSeverity(cellText(row, "minimum")); ok {
		svc.reply.Set("minimum_severity", level)
		retention = fmt.Sprintf(logMinRead, level)
	} else {
		svc.reply.Set("note", fmt.Sprintf(logMinUnread, cellText(row, "minimum")))
	}
	note := []string{fmt.Sprintf(logNoteRetention, retention)}
	if enabled == false {
		note = append(note, logNoteDisabled)
	}
	if len(rows) > 1 {
		svc.reply.Set("components_answered", len(rows))
	}
	return svc, ms, note, nil
}
