package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// AlarmForceClear is n4_alarm_force_clear: one forceClear call on the alarm channel [ev: retro
// lab-415-alarms-and-kit-module Δ8]. Station side (box-rt BAlarmChannel.java:683-715): the call
// needs adminWrite on each record's alarm class (process, line 927-930); each record is set to
// sourceState normal and ackState acked, gets the alarmData key forceCleared = the user, an ackTime
// and a normalTime when it had none and a new lastUpdate, is routed (alarmService.routeAlarm, so the
// alarm database updates the same record: it is kept, now closed) and to its source
// (doRouteToSource), and an audit record is written (doAuditForceClear). The source component is
// not touched: if the condition still holds the extension alarms again as a new record. No inverse.
var AlarmForceClear = plan.Impl{ScopeOrds: func(*pyjson.Object) []any { return nil }, PlanWith: clearPlan,
	Readback: clearReadback, Unapplied: clearUnapplied}

const (
	toolClear = "n4_alarm_force_clear"
	// clearQuery reads a record's uuid, source, source and ack state tags and who force cleared it.
	clearQuery = "select uuid, source, sourceState.encodeToString, ackState.encodeToString, alarmData.forceCleared"
	clearUndo  = "a force clear cannot be undone: there is no inverse and n4_rollback cannot reverse it"
	clearAdmin = "the station needs adminWrite (not operatorWrite) on each record's alarm class and names a class it refuses in the " +
		"reply, which makes the verdict mismatch; the record is kept in the alarm database as normal and acked with the user " +
		"in alarmData.forceCleared, and a condition that still holds raises a new alarm"
	msgClearClosed = "already normal and acked, nothing to clear: %s"
)

var clearFields = []string{"uuid", "source", "source_state", "ack_state", "force_cleared"}

// isClosed is a record that is normal and acked (the state forceClear leaves; the tags are
// compared, never display text).
func isClosed(row *pyjson.Object) bool {
	return strings.EqualFold(cellText(row, "source_state"), "normal") &&
		strings.EqualFold(cellText(row, "ack_state"), "acked")
}

func clearPlan(c plan.Client, args *pyjson.Object, w *plan.State, _ *session.Session) (*plan.Planned, error) {
	t, _, err := loadAlarmTargets(c, args, alarmClearKey, clearQuery, clearFields)
	if err != nil {
		return nil, err
	}
	if err := refuseAlarmRecords(toolClear, t, w, msgClearClosed, isClosed); err != nil {
		return nil, err
	}
	return &plan.Planned{Ops: []any{plan.ChannelOp(ackChannel, alarmClearKey, obj("ids", t.ids))},
		Notes: []any{clearUndo, clearAdmin}, Data: t.ids}, nil
}

// clearReadback re-reads the records: verified when the station named no refused class and every
// record exists as normal and acked; a record that is gone is a mismatch (the handler keeps it).
func clearReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	ids := p.Data.([]any)
	rows, err := readAlarmRows(c.(ordReader), ids, clearQuery, clearFields) // the plan proved it
	if err != nil {
		return nil, nil, nil, "", err
	}
	shown, ok := refusedClasses(replies[0])
	records, open := []any{}, []any{}
	for _, id := range ids {
		row := rows[id.(string)]
		if row == nil || !isClosed(row) {
			open, ok = append(open, id), false
		}
		records = append(records, obj("uuid", id, "source_state", orNil(cellText(row, "source_state")),
			"ack_state", orNil(cellText(row, "ack_state")), "force_cleared_by", clearedBy(row)))
	}
	verdict := "verified"
	if !ok {
		verdict = "mismatch"
	}
	observed := withClassSlots(obj("records", records, "not_closed", open, "permission_failed_classes", shown), c, shown)
	return obj("uuids", ids), replies[0], observed, verdict, nil
}

// clearedBy is the alarmData forceCleared user of a record (nil when it holds none).
func clearedBy(row *pyjson.Object) any {
	if s := cellText(row, "force_cleared"); s != "" && s != noteNULL {
		return s
	}
	return nil
}

// clearUnapplied is true when the station refused the call and every record is still as planned
// (none closed): the plan refused closed records, so a closed one now was cleared.
func clearUnapplied(c plan.Client, _ *pyjson.Object, p *plan.Planned) (bool, error) {
	r, ok := c.(ordReader)
	if !ok {
		return false, nil
	}
	ids := p.Data.([]any)
	rows, err := readAlarmRows(r, ids, clearQuery, clearFields)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if row := rows[id.(string)]; row == nil || isClosed(row) {
			return false, nil
		}
	}
	return true, nil
}
