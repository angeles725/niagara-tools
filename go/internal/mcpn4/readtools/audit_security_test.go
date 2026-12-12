package readtools_test

// n4_read_audit(history="security") (#1197): the records of /<station>/SecurityHistory
// (timestamp, operation, userName, message), newest first, with the failures per user and the
// time-outs of the window. Fake station only: the column names come from BSecurityAuditRecord
// (research corpus 4.14.0.162), not from a live station.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const (
	secHead    = "Encode To String,Operation,User Name,Message\n"
	secSelect  = "history:/FakeStation/SecurityHistory|bql:select timestamp.encodeToString, operation, userName, message"
	secTail    = " order by timestamp desc|view:file:ITableToCsv"
	secFailQ   = "|bql:select userName where operation = 'Login Failure'"
	secTimeout = "select count(*) where operation = 'Logout (Timeout)'"
	// secRecords are four records newest first.
	secRecords = secHead +
		"2026-11-16T10:05:00.000-06:00,Login Failure,mallory,/ | 10.0.0.9\n" +
		"2026-11-16T09:40:00.000-06:00,Logout (Timeout),operador,/ | 10.0.0.4\n" +
		"2026-11-16T09:00:00.000-06:00,Login,admin,/ | 10.0.0.2\n" +
		"2026-11-15T18:30:00.000-06:00,Login Failure,\"mallory\",\"/ | 10.0.0.9, retry\"\n"
	secFailures = "User Name\nmallory\nadmin\nmallory\n"
)

// secServer is a connected server whose SecurityHistory answers body (the records), count (their
// count), failures (the users of the Login Failure records) and timeouts (their count).
func secServer(t *testing.T, body, count, failures, timeouts string) *readtoolstest.Server {
	t.Helper()
	now := time.Date(2026, 11, 16, 17, 0, 0, 0, time.UTC)
	saved := bql.Now
	bql.Now = func() time.Time { return now }
	t.Cleanup(func() { bql.Now = saved })
	s := readtoolstest.NewServer(readtoolstest.NewStation(), session.Config{})
	s.Connect(t)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "order by timestamp asc", Body: auditOldest},
		{Needle: secTimeout, Body: "count(toString)\n" + timeouts + "\n"},
		{Needle: secFailQ, Body: failures},
		{Needle: "select count(*)", Body: "count(toString)\n" + count + "\n"},
		{Needle: "userName, message", Body: body},
	}
	return s
}

func TestReadAuditSecurityReturnsTheFourColumnsAndTheCountsOfTheWindow(t *testing.T) {
	s := secServer(t, secRecords, "4", secFailures, "1")
	out := callOK(t, s, "n4_read_audit", "history", "security")
	want := []string{secSelect + secTail,
		"history:/FakeStation/SecurityHistory|bql:select count(*)|view:file:ITableToCsv",
		"history:/FakeStation/SecurityHistory" + secFailQ + " order by timestamp desc|view:file:ITableToCsv",
		"history:/FakeStation/SecurityHistory|bql:" + secTimeout + "|view:file:ITableToCsv"}
	if got := sent(s); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("ORDs sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	rows := auditRows(t, out)
	first := "{'timestamp': '2026-11-16T10:05:00.000-06:00', 'operation': 'Login Failure', 'user': 'mallory', 'message': '/ | 10.0.0.9'}"
	if len(rows) != 4 || pyjson.Repr(rows[0]) != first || !strings.Contains(pyjson.Repr(rows[3]), "'message': '/ | 10.0.0.9, retry'") {
		t.Fatalf("rows %s", pyjson.Repr(rows))
	}
	if field(out, "history_id") != "/FakeStation/SecurityHistory" || field(out, "history") != "security" ||
		field(out, "order") != "newest_first" || field(out, "truncated") != false || field(out, "total_records") != 4 ||
		field(out, "row_count") != 4 || field(out, "timeouts") != 1 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if got := pyjson.Repr(field(out, "failures_by_user")); got != "[{'user': 'mallory', 'failures': 2}, {'user': 'admin', 'failures': 1}]" {
		t.Errorf("failures_by_user %s", got)
	}
	if field(out, "failures_total") != 3 || strings.Contains(pyjson.Str(field(out, "note")), "links, schedules") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAuditSecurityHonoursEachFilter(t *testing.T) {
	s := secServer(t, secRecords, "2", "User Name\nmallory\n", "0")
	callOK(t, s, "n4_read_audit", "history", "security", "user", "mallory", "operation", "Login Failure", "period", "today", "limit", pyjson.IntLiteral("5"))
	got := strings.Join(sent(s), "\n")
	where := "userName = 'mallory' and operation = 'Login Failure'"
	for _, part := range []string{
		"SecurityHistory?period=today|bql:select timestamp.encodeToString, operation, userName, message where " + where + " order by timestamp desc",
		"SecurityHistory?period=today|bql:select count(*) where " + where + "|",
		// the failures and the time-outs of the window keep the user and the period, not the operation
		"SecurityHistory?period=today" + secFailQ + " and userName = 'mallory' order by timestamp desc",
		"SecurityHistory?period=today|bql:" + secTimeout + " and userName = 'mallory'|"} {
		if !strings.Contains(got, part) {
			t.Errorf("ORDs sent %s\nlack %s", got, part)
		}
	}
	s = secServer(t, secRecords, "1", secFailures, "0")
	callOK(t, s, "n4_read_audit", "history", "security", "operation", "Logout (Timeout)", "start", "24h", "end", "2026-11-16T10:30:00.000-06:00")
	if got := strings.Join(sent(s), "\n"); !strings.Contains(got, "SecurityHistory?start=2026-11-15T17:00:00.000Z;end=2026-11-16T10:30:00.000-06:00|bql:select timestamp.encodeToString, operation, userName, message where operation = 'Logout (Timeout)' order by") {
		t.Errorf("ORDs sent %s", got)
	}
}

func TestReadAuditSecurityRefusesBeforeAnyRequest(t *testing.T) {
	for _, kv := range [][]any{
		{"user", "admin' or userName like '*"},
		{"user", "a$27$20or$20userName$20like$20$27$2a"},
		{"operation", "Added"}, // an AuditHistory operation that SecurityHistory never holds
		{"target", "station:|slot:/Plant"},
		{"target_glob", "/Plant/*"},
		{"slot", "overAmpsDelay"},
		{"period", "today", "start", "24h"},
		{"start", "yesterday"},
	} {
		s := secServer(t, secRecords, "4", secFailures, "1")
		text := callFail(t, s, "n4_read_audit", append([]any{"history", "security"}, kv...)...)
		if len(sent(s)) != 0 {
			t.Errorf("%v sent %v before refusing: %s", kv, sent(s), text)
		}
	}
	s := secServer(t, secRecords, "4", secFailures, "1")
	if text := rpcError(t, s, "n4_read_audit", "history", "elsewhere"); len(sent(s)) != 0 || !strings.Contains(text, "history") {
		t.Errorf("history outside the enum: %s, sent %v", text, sent(s))
	}
	s = secServer(t, secRecords, "4", secFailures, "1") // a login operation asked of the AuditHistory names the security history
	if text := callFail(t, s, "n4_read_audit", "operation", "Login Failure"); len(sent(s)) != 0 || !strings.Contains(text, `history="security"`) {
		t.Errorf("Login Failure on the audit history: %s, sent %v", text, sent(s))
	}
}

func TestReadAuditSecurityOnAStationWithoutTheHistoryIsANoteNotAnError(t *testing.T) {
	s := secServer(t, secRecords, "4", secFailures, "1")
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "SecurityHistory", Code: 400}}
	out := callOK(t, s, "n4_read_audit", "history", "security")
	note := pyjson.Str(field(out, "note"))
	if len(auditRows(t, out)) != 0 || field(out, "row_count") != 0 || field(out, "total_records") != nil ||
		field(out, "timeouts") != nil || field(out, "failures_by_user") != nil ||
		!strings.Contains(note, "SecurityHistory") || !strings.Contains(note, "SecurityAuditHistorySource") || !strings.Contains(note, "HTTP 400") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if len(sent(s)) != 1 {
		t.Errorf("ORDs sent %q: after the refused read nothing else is asked", sent(s))
	}
	s = secServer(t, secRecords, "4", secFailures, "1") // a station that refuses the login is still an error
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "SecurityHistory", Code: 401}}
	callFail(t, s, "n4_read_audit", "history", "security")
}

func TestReadAuditSecuritySaysWhenMoreRecordsMatchThanTheLimit(t *testing.T) {
	s := secServer(t, secRecords, "57", secFailures, "null")
	out := callOK(t, s, "n4_read_audit", "history", "security", "limit", pyjson.IntLiteral("2"))
	if len(auditRows(t, out)) != 2 || field(out, "truncated") != true || field(out, "total_records") != 57 ||
		field(out, "timeouts") != nil || !strings.Contains(pyjson.Str(field(out, "timeouts_note")), "count") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAuditSecurityCutsTheFailureReadAndSaysSo(t *testing.T) {
	var b strings.Builder
	b.WriteString("User Name\n")
	for i := 0; i < 5001; i++ {
		fmt.Fprintf(&b, "u%d\n", i%3)
	}
	s := secServer(t, secRecords, "4", b.String(), "0")
	out := callOK(t, s, "n4_read_audit", "history", "security")
	if field(out, "failures_total") != 5000 || !strings.Contains(pyjson.Str(field(out, "failures_note")), "newest 5000") {
		t.Errorf("failures_total %v, note %v", field(out, "failures_total"), field(out, "failures_note"))
	}
}

func TestReadAuditSecurityEmptyAnswersWithTheOldestRecordItHolds(t *testing.T) {
	s := secServer(t, secHead, "0", "User Name\n", "0")
	out := callOK(t, s, "n4_read_audit", "history", "security", "user", "mallory", "start", "30d")
	w := windowOf(t, out)
	if field(out, "total_records") != 0 || field(w, "oldest_record") != auditOldestOK ||
		!strings.Contains(pyjson.Str(field(out, "warning")), "before the oldest record") ||
		pyjson.Repr(field(out, "failures_by_user")) != "[]" || field(out, "timeouts") != 0 || len(sent(s)) != 2 {
		t.Errorf("reply %s, ORDs %q", pyjson.Repr(out), sent(s))
	}
}

// The default and history="audit" read the AuditHistory, as before.
func TestReadAuditWithHistoryAuditIsTheDefaultRead(t *testing.T) {
	s := auditServer(t, auditRecords, "3")
	out := callOK(t, s, "n4_read_audit", "history", "audit", "user", "admin")
	if got := strings.Join(sent(s), "\n"); !strings.Contains(got, "history:/FakeStation/AuditHistory|bql:select timestamp.encodeToString, operation, target") ||
		strings.Contains(got, "Security") || len(auditRows(t, out)) != 3 || hasField(out, "failures_by_user") {
		t.Errorf("ORDs sent %s, reply %s", got, pyjson.Repr(out))
	}
}
