package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The part shared by n4_alarm_note and n4_alarm_force_clear [ev: retro lab-415-alarms-and-kit-module
// Δ8]: both are one call of the station's alarm channel, as n4_ack_alarm, on records chosen by uuid.
// The station side is box-rt BAlarmChannel.process (decompiled box-rt 4.14.0, BAlarmChannel.java
// :888-1025): for each id it loads the record (an unknown id throws, which aborts the call after the
// records before it were already changed), checks the user's permission on the record's alarm class
// (operatorWrite; adminWrite for forceClear) and runs the operation; the reply is the list of the
// alarm class display names the user may not change. The stock client sends the same bodies
// (bajaScript AlarmSpace.js:301-326, comm.js:1202-1219).

const (
	alarmNoteKey  = "addNoteToAlarms"
	alarmClearKey = "forceClear"
)

// Messages shared by the two tools, as data.
const (
	msgAlarmRefused = "%s refused, nothing was planned: %s"
)

// alarmTargets are the checked uuids of a call and the rows its first read answered by uuid.
type alarmTargets struct {
	ids  []any
	rows map[string]*pyjson.Object
}

// readAlarmRows is the records among ids that exist, by uuid, as the select query names fields by
// position (the first is the uuid). The uuids were checked against uuidRe: no quote reaches the clause.
func readAlarmRows(r ordReader, ids []any, query string, fields []string) (map[string]*pyjson.Object, error) {
	terms := make([]string, len(ids))
	for i, id := range ids {
		terms[i] = "uuid = '" + id.(string) + "'"
	}
	text, cut, err := r.GetOrd(bql.ComposeAlarmOrd(query, "("+strings.Join(terms, " or ")+")", ""), ackTimeout, bql.MaxResponseBytes)
	if err != nil {
		return nil, err
	}
	if cut {
		text = bql.CompleteRecords(text)
	}
	columns, rows, _, err := bql.ParseCSV(text, maxAckIDs, []int{})
	if err != nil {
		return nil, err
	}
	keyed, err := bql.ByPosition(columns, rows, fields)
	if err != nil {
		return nil, err
	}
	out := map[string]*pyjson.Object{}
	for _, row := range keyed {
		out[strings.ToLower(pyjson.Str(get(row, "uuid")))] = row
	}
	return out, nil
}

// loadAlarmTargets checks uuids, that the client can Call the alarm channel key and read alarms,
// then reads the records (query's columns named fields).
func loadAlarmTargets(c plan.Client, args *pyjson.Object, key, query string, fields []string) (*alarmTargets, ordReader, error) {
	ids, err := ackIDs(args)
	if err != nil {
		return nil, nil, err
	}
	if !plan.CanCall(c) {
		return nil, nil, plan.NoChannelError(ackChannel, key)
	}
	r, ok := c.(ordReader)
	if !ok {
		return nil, nil, plan.ToolError(msgAckNoReader)
	}
	rows, err := readAlarmRows(r, ids, query, fields)
	if err != nil {
		return nil, nil, err
	}
	return &alarmTargets{ids, rows}, r, nil
}

// refuseAlarmRecords refuses, naming them, the uuids with no record, a source outside the write
// scope or not a slot path (sourceOrd, as n4_ack_alarm) and, when unfit is given, the records it
// says the tool cannot change (listed under unfitMsg, which has one %s for the uuids).
func refuseAlarmRecords(tool string, t *alarmTargets, w *plan.State, unfitMsg string, unfit func(*pyjson.Object) bool) error {
	var missing, outside, unparsed, bad []string
	for _, id := range t.ids {
		row, found := t.rows[id.(string)]
		source := cellText(row, "source")
		ord, parsed := sourceOrd(source)
		switch {
		case !found:
			missing = append(missing, id.(string))
		case !parsed:
			unparsed = append(unparsed, fmt.Sprintf(msgAckSourceOf, id, source))
		case w.Scope.Check(ord) != nil:
			outside = append(outside, fmt.Sprintf(msgAckSourceOf, id, source))
		case unfit != nil && unfit(row):
			bad = append(bad, id.(string))
		}
	}
	var why []string
	for _, g := range []struct {
		msg  string
		list []string
	}{{msgAckMissing, missing}, {msgAckOutside, outside}, {msgAckUnparsed, unparsed}, {unfitMsg, bad}} {
		if g.list != nil {
			why = append(why, fmt.Sprintf(g.msg, strings.Join(g.list, ", ")))
		}
	}
	if why != nil {
		return plan.ToolError(fmt.Sprintf(msgAlarmRefused, tool, strings.Join(why, "; ")))
	}
	return nil
}

// cellText is the text of a row's cell, "" for a missing row or cell (never Python's "None").
func cellText(row *pyjson.Object, key string) string {
	if row == nil {
		return ""
	}
	v, _ := row.Get(key)
	if v == nil {
		return ""
	}
	return pyjson.Str(v)
}

// refusedClasses is the station's reply of a call: the alarm class display names the user may not
// change (an empty list: none), and false when the reply is not that list.
func refusedClasses(reply any) (shown any, none bool) {
	failed, isList := reply.([]any)
	if !isList {
		return reply, false
	}
	return failed, len(failed) == 0
}
