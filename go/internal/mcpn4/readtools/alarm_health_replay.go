package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The replay reads of one station of n4_alarm_health remote=true: the count of the records of its
// classes with a lastUpdate later than its mark, when there are some the oldest of them (one row), and the
// count of the records older than that one, from which the appends before the trim come:
// (capacity - records) + older, the free slots first, then one eviction per append, oldest first.

const (
	notChecked    = "not_checked"
	neverSent     = "never_sent"
	msgNoCapacity = "the alarm database head-room is not known (%s)"
	msgNoOldest   = "the oldest pending record could not be read (%s)"
	msgNoOlder    = "the records older than the oldest pending one could not be counted (%s)"
	msgNoMark     = "the mark %q is not a time the station can be asked about"
	msgNoStation  = "station_not_found: remoteStation %q names no NiagaraStation"
)

// remoteEntry is the entry of one station and the milliseconds its reads took.
func (t *Tools) remoteEntry(s *remoteStation, db, dbNote any, timeout int) (*pyjson.Object, int) {
	var station any
	if s.name != "" {
		station = s.name
	}
	entry := obj("station", station, "recipients", s.recipients, "classes", strs(s.classes), "last_send", nil)
	set := func(value any, note string) {
		entry.Set("pending_replay", value)
		if note != "" {
			entry.Set("pending_replay_note", note)
		}
	}
	if s.delivery == nil {
		set(notChecked, strings.TrimSpace(s.note))
		return entry, 0
	}
	if get(s.delivery, "station_exists") != true {
		set(notChecked, fmt.Sprintf(msgNoStation, s.name))
		return entry, 0
	}
	mark := get(s.delivery, "last_send")
	entry.Set("last_send", mark)
	text, hasMark := mark.(string)
	if !hasMark {
		set(neverSent, remoteNeverSent)
		return entry, 0
	}
	if len(s.classes) == 0 {
		set(notChecked, remoteNoClasses)
		return entry, 0
	}
	_, ms, ok := bql.ResolveTime(text)
	if !ok {
		set(notChecked, fmt.Sprintf(msgNoMark, text))
		return entry, 0
	}
	where, err := pendingWhere(s.classes, ms)
	if err != nil {
		set(notChecked, err.Error())
		return entry, 0
	}
	count, note, took := t.countRows(bql.ComposeAlarmOrd(bql.AlarmCountQuery, where, ""), timeout)
	n, counted := count.(int)
	if !counted {
		set(nil, note)
		return entry, took
	}
	if n == 0 {
		set(obj("count", 0, "oldest_alarm_time", nil, "records_before_trim", nil), "")
		return entry, took
	}
	pending := obj("count", n, "oldest_alarm_time", nil, "records_before_trim", notChecked)
	set(pending, "")
	oldest, oldestNote, more := t.oldestPending(where, timeout)
	took += more
	if oldest == "" {
		pending.Set("records_before_trim_note", oldestNote)
		return entry, took
	}
	pending.Set("oldest_alarm_time", oldest)
	before, beforeNote, more := t.appendsBeforeTrim(oldest, db, dbNote, timeout)
	if beforeNote != "" {
		pending.Set("records_before_trim_note", beforeNote)
	} else {
		pending.Set("records_before_trim", before)
	}
	return entry, took + more
}

// pendingWhere is the where clause of the records of classes with a lastUpdate later than ms.
func pendingWhere(classes []string, ms int64) (string, error) {
	terms := make([]string, 0, len(classes))
	for _, c := range classes {
		term, err := bql.AlarmWhere(bql.AlarmFilter{AlarmClass: c})
		if err != nil {
			return "", err
		}
		terms = append(terms, term)
	}
	return fmt.Sprintf("(%s) and lastUpdate.millis > %d", strings.Join(terms, " or "), ms), nil
}

// oldestPending is the alarm time of the oldest pending record ("" and why when it cannot be read).
func (t *Tools) oldestPending(where string, timeout int) (string, string, int) {
	ord := bql.ComposeAlarmOrd("select timestamp.encodeToString", where, " order by timestamp asc")
	columns, rows, _, took, err := t.fetchHistory(ord, 1, timeout)
	var keyed []*pyjson.Object
	if err == nil {
		keyed, err = bql.ByPosition(columns, rows, []string{"time"})
	}
	if err != nil {
		return "", fmt.Sprintf(msgNoOldest, err.Error()), took
	}
	if len(keyed) == 0 || strings.TrimSpace(pyjson.Str(get(keyed[0], "time"))) == "" {
		return "", fmt.Sprintf(msgNoOldest, "no row answered"), took
	}
	return strings.TrimSpace(pyjson.Str(get(keyed[0], "time"))), "", took
}

// appendsBeforeTrim is (capacity - records) + the records older than oldest, or why it is not known.
func (t *Tools) appendsBeforeTrim(oldest string, db, dbNote any, timeout int) (int, string, int) {
	head, _ := db.(*pyjson.Object)
	if head == nil {
		return 0, fmt.Sprintf(msgNoCapacity, pyjson.Str(dbNote)), 0
	}
	_, ms, ok := bql.ResolveTime(oldest)
	if !ok {
		return 0, fmt.Sprintf(msgNoOlder, fmt.Sprintf(msgNoMark, oldest)), 0
	}
	older, note, took := t.countRows(bql.ComposeAlarmOrd(bql.AlarmCountQuery, fmt.Sprintf("timestamp.millis < %d", ms), ""), timeout)
	n, counted := older.(int)
	if !counted {
		return 0, fmt.Sprintf(msgNoOlder, note), took
	}
	free := get(head, "capacity").(int) - get(head, "records").(int)
	return max(free, 0) + n, "", took
}
