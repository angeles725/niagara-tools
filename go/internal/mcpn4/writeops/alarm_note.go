package writeops

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// AlarmNote is n4_alarm_note: one addNoteToAlarms call on the alarm channel [ev: retro
// lab-415-alarms-and-kit-module Δ8]. Station side (box-rt BAlarmChannel.java:649-681): for each
// record it puts "## <now> - <user> ##\n<note>\n\n" before the alarmData key "notes" (newest
// first), then re-routes the record to its recipients and its source (routeAlarm, doRouteToSource).
// An empty note is silently skipped by the station, so the tool refuses it. No inverse: the
// station has no remove-note call.
var AlarmNote = plan.Impl{ScopeOrds: func(*pyjson.Object) []any { return nil }, PlanWith: notePlan,
	Readback: noteReadback, Unapplied: noteUnapplied}

const (
	toolNote    = "n4_alarm_note"
	maxNoteRune = 1000
	// noteQuery reads a record's uuid, source and the alarmData key notes by position; the station
	// shows a record without notes as NULL.
	noteQuery  = "select uuid, source, alarmData.notes"
	noteNULL   = "NULL"
	noteUndo   = "a note cannot be removed: there is no inverse and n4_rollback cannot reverse it"
	noteRoutes = "the station re-routes each record to its recipients after adding the note (BAlarmChannel.addNoteToAlarms: " +
		"routeAlarm and doRouteToSource), so a console or email recipient may see the record again; it needs operatorWrite " +
		"on each record's alarm class and names a class it refuses in the reply, which makes the verdict mismatch"
	msgNoteText = "notes must be a non-empty string of at most %d characters (the station ignores an empty note)"
)

var noteFields = []string{"uuid", "source", "notes"}

// noteData is what the read-back needs: the uuids, the note and how often each record held it.
type noteData struct {
	ids    []any
	text   string
	before map[string]int
}

func notePlan(c plan.Client, args *pyjson.Object, w *plan.State, _ *session.Session) (*plan.Planned, error) {
	v, _ := args.Get("notes")
	text, isStr := v.(string)
	if !isStr || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > maxNoteRune {
		return nil, plan.ToolError(fmt.Sprintf(msgNoteText, maxNoteRune))
	}
	t, _, err := loadAlarmTargets(c, args, alarmNoteKey, noteQuery, noteFields)
	if err != nil {
		return nil, err
	}
	if err := refuseAlarmRecords(toolNote, t, w, "", nil); err != nil {
		return nil, err
	}
	d := noteData{ids: t.ids, text: text, before: map[string]int{}}
	for _, id := range t.ids {
		d.before[id.(string)] = noteCount(cellText(t.rows[id.(string)], "notes"), text)
	}
	body := obj("ids", t.ids, "notes", text, "a", false) // the stock client's AlarmSpace.addNoteToAlarms body
	return &plan.Planned{Ops: []any{plan.ChannelOp(ackChannel, alarmNoteKey, body)}, Notes: []any{noteUndo, noteRoutes},
		Data: d}, nil
}

// noteCount is how often text is in a notes cell. The CSV reader drops control characters
// (newlines included), so the note is compared the same way; a cell of NULL holds none.
func noteCount(notes, text string) int {
	want := bql.StripControl(text)
	if notes == noteNULL || want == "" {
		return 0
	}
	return strings.Count(notes, want)
}

// noteReadback re-reads the notes: verified when the station named no refused class and every
// record holds the note once more than before.
func noteReadback(c plan.Client, args *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	d := p.Data.(noteData)
	rows, err := readAlarmRows(c.(ordReader), d.ids, noteQuery, noteFields) // the plan proved it
	if err != nil {
		return nil, nil, nil, "", err
	}
	shown, ok := refusedClasses(replies[0])
	records, short := []any{}, []any{}
	for _, id := range d.ids {
		row, now := rows[id.(string)], 0
		if row != nil {
			now = noteCount(cellText(row, "notes"), d.text)
		}
		added := row != nil && now > d.before[id.(string)]
		if !added {
			short, ok = append(short, id), false
		}
		records = append(records, obj("uuid", id, "note_added", added, "latest", noteHead(cellText(row, "notes"))))
	}
	verdict := "verified"
	if !ok {
		verdict = "mismatch"
	}
	observed := withClassSlots(obj("records", records, "without_note", short, "permission_failed_classes", shown), c, shown)
	return obj("uuids", d.ids, "notes", d.text), replies[0], observed, verdict, nil
}

// noteHead is the start of a notes cell (the newest note comes first), for the reply.
func noteHead(s string) any {
	if s == "" || s == noteNULL {
		return nil
	}
	if r := []rune(s); len(r) > 200 {
		return string(r[:200]) + "..."
	}
	return s
}

// noteUnapplied is true when the station refused the call and no record holds the note more than before.
func noteUnapplied(c plan.Client, _ *pyjson.Object, p *plan.Planned) (bool, error) {
	r, ok := c.(ordReader)
	if !ok {
		return false, nil
	}
	d := p.Data.(noteData)
	rows, err := readAlarmRows(r, d.ids, noteQuery, noteFields)
	if err != nil {
		return false, err
	}
	for _, id := range d.ids {
		if row := rows[id.(string)]; row == nil || noteCount(cellText(row, "notes"), d.text) > d.before[id.(string)] {
			return false, nil
		}
	}
	return true, nil
}
