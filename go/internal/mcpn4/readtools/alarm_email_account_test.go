package readtools_test

// n4_list_alarm_classes audit=true reads the outgoing account behind each email recipient (#1214): one
// select over email:OutgoingAccount, sent only when the station has an email recipient, joined by account
// name. The columns are named, never selected as a whole: the host, the account name, the password and
// the authenticator are never read.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const (
	accountsNeedle = "from email:OutgoingAccount"
	accountsHead   = "Slot Path,Name,Enabled,Status,Persistent,Queue Size,Max Queue Size,Number Sent,Max Sendable Per Day," +
		"Number Discarded,Last Discard,Last Discard Cause,Pollrate,Last Poll Failure Cause\n"
	accountsOrd = "station:|slot:/|bql:select slotPath, name, enabled, status, persistent, queueSize, maxQueueSize, numberSent, " +
		"maxSendablePerDay, numberDiscarded, lastDiscard.encodeToString, lastDiscardCause, pollrate, lastPollFailureCause " +
		"from email:OutgoingAccount|view:file:ITableToCsv"
)

// account is one account row; the figures are the columns in order after the name.
func account(name, enabled, status, persistent, queue, maxQueue, sent, cap, discarded, lastDiscard, cause, pollrate, pollFail string) string {
	return "slot:/Services/EmailService/" + name + "," + name + "," + enabled + "," + status + "," + persistent + "," + queue + "," +
		maxQueue + "," + sent + "," + cap + "," + discarded + "," + lastDiscard + "," + cause + "," + pollrate + "," + pollFail + "\n"
}

// healthyAccount is a persistent, enabled account with room in its queue and its daily cap.
func healthyAccount(name string) string {
	return account(name, "true", "{ok}", "true", "0", "100", "10", "100", "0", epochTime, "", "60000", "")
}

// accountServer is classesServer with the Mail recipient naming emailAccount and the account list rows.
func accountServer(t *testing.T, emailAccount, rows string) *readtoolstest.Server {
	t.Helper()
	s := classesServer(t)
	mail := append([][]any{{"", "h", "r2"}, {"to", "v", "ops@example.com"}, {"emailAccount", "v", emailAccount}},
		routeLink("Link", "station:|slot:/Services/AlarmService/Critical", "alarm", "routeAlarm")...)
	s.Station.Trees["station:|slot:"+servicePath+"/Mail"] = nodes(mail...)
	s.Station.OrdRoutes = append(s.Station.OrdRoutes, readtoolstest.OrdRoute{Needle: accountsNeedle, Body: accountsHead + rows})
	return s
}

func mailEntry(t *testing.T, out *pyjson.Object) *pyjson.Object {
	t.Helper()
	for _, r := range field(out, "recipients").([]any) {
		if e := r.(*pyjson.Object); field(e, "path") == servicePath+"/Mail" {
			return e
		}
	}
	t.Fatalf("no Mail recipient: %s", pyjson.Repr(field(out, "recipients")))
	return nil
}

func problemsOf(e *pyjson.Object) string { return pyjson.Repr(field(e, "problems")) }

func TestAuditReadsTheOutgoingAccountBehindAnEmailRecipient(t *testing.T) {
	s := accountServer(t, "Relay", healthyAccount("Relay")+healthyAccount("Other"))
	e := mailEntry(t, callOK(t, s, "n4_list_alarm_classes", "audit", true))
	want := "{'exists': True, 'enabled': True, 'status': '{ok}', 'persistent': True, 'queue_size': 0, 'max_queue_size': 100, " +
		"'number_sent': 10, 'max_sendable_per_day': 100, 'number_discarded': 0, 'last_discard': None, " +
		"'last_discard_cause': None, 'pollrate': '60000', 'last_poll_failure_cause': None}"
	if got := pyjson.Repr(field(e, "account")); got != want {
		t.Errorf("account\n got %s\nwant %s", got, want)
	}
	if got := problemsOf(e); got != "[]" {
		t.Errorf("a healthy persistent account has problems %s", got)
	}
	if got := sent(s); len(got) != 3 || got[2] != accountsOrd { // the two selects, one account select
		t.Errorf("ORDs sent %q", got)
	}
	for _, ord := range sent(s) {
		for _, never := range []string{"hostname", "password", "authenticator", "select *", "account,"} {
			if strings.Contains(ord, "OutgoingAccount") && strings.Contains(ord, never) {
				t.Errorf("the account select names %q", never)
			}
		}
	}
}

func TestAuditNamesEachProblemOfTheAccountOnItsOwnFixture(t *testing.T) {
	for name, tc := range map[string]struct{ emailAccount, rows, want string }{
		"account_not_found": {"Nope", healthyAccount("Relay"), `account_not_found: emailAccount "Nope" names no outgoing account`},
		"account_disabled": {"Relay", account("Relay", "false", "{disabled}", "true", "0", "100", "10", "100", "0", epochTime, "", "60000", ""),
			`account_disabled: the outgoing account "Relay" is disabled`},
		"not_persistent": {"Relay", account("Relay", "true", "{ok}", "false", "0", "100", "10", "100", "0", epochTime, "", "60000", ""),
			`not_persistent: the account "Relay" keeps its queue in memory, so a station restart loses the queued alarm email`},
		"discarding": {"Relay", account("Relay", "true", "{ok}", "true", "0", "100", "10", "100", "4", sendOK, "Queue is full", "60000", ""),
			`discarding: the account "Relay" discarded 4 email(s), the last at ` + sendOK + `: Queue is full`},
		"near_daily_cap": {"Relay", account("Relay", "true", "{ok}", "true", "0", "100", "90", "100", "0", epochTime, "", "60000", ""),
			`near_daily_cap: the account "Relay" has sent 90 of its 100 emails a day`},
		"queue_near_full": {"Relay", account("Relay", "true", "{ok}", "true", "95", "100", "10", "100", "0", epochTime, "", "60000", ""),
			`queue_near_full: the account "Relay" queues 95 of 100 emails`},
	} {
		e := mailEntry(t, callOK(t, accountServer(t, tc.emailAccount, tc.rows), "n4_list_alarm_classes", "audit", true))
		got := problemsOf(e)
		if !strings.Contains(got, tc.want) || strings.Count(got, ": ") != strings.Count(tc.want, ": ") {
			t.Errorf("%s: problems %s\nwant exactly %s", name, got, tc.want)
		}
	}
}

func TestAuditAccountThresholdsAreNinetyPercentAndAbove(t *testing.T) {
	below := account("Relay", "true", "{ok}", "true", "89", "100", "89", "100", "0", epochTime, "", "60000", "")
	e := mailEntry(t, callOK(t, accountServer(t, "Relay", below), "n4_list_alarm_classes", "audit", true))
	if got := problemsOf(e); got != "[]" {
		t.Errorf("89 %% is not near: problems %s", got)
	}
}

func TestAuditAccountGivesAnUnknownAccountsFiguresAsNull(t *testing.T) {
	e := mailEntry(t, callOK(t, accountServer(t, "Nope", healthyAccount("Relay")), "n4_list_alarm_classes", "audit", true))
	want := "{'exists': False, 'enabled': None, 'status': None, 'persistent': None, 'queue_size': None, 'max_queue_size': None, " +
		"'number_sent': None, 'max_sendable_per_day': None, 'number_discarded': None, 'last_discard': None, " +
		"'last_discard_cause': None, 'pollrate': None, 'last_poll_failure_cause': None}"
	if got := pyjson.Repr(field(e, "account")); got != want {
		t.Errorf("account\n got %s\nwant %s", got, want)
	}
}

func TestAuditAccountFailedQueryIsNullWithANoteAndNotClean(t *testing.T) {
	s := accountServer(t, "Relay", healthyAccount("Relay"))
	s.Station.OrdRoutes[len(s.Station.OrdRoutes)-1].Code = 400
	e := mailEntry(t, callOK(t, s, "n4_list_alarm_classes", "audit", true))
	if v, ok := e.Get("account"); !ok || v != nil {
		t.Errorf("account %v", v)
	}
	if note := pyjson.Str(field(e, "account_note")); !strings.Contains(note, "outgoing account") || !strings.Contains(note, "not read") {
		t.Errorf("account_note %q", note)
	}
	if got := problemsOf(e); !strings.Contains(got, "account_unread: ") {
		t.Errorf("problems %s", got)
	}
}

func TestAuditAccountOfARecipientThatNamesNoneIsNotJoined(t *testing.T) {
	e := mailEntry(t, callOK(t, accountServer(t, "", healthyAccount("Relay")), "n4_list_alarm_classes", "audit", true))
	if v, ok := e.Get("account"); !ok || v != nil {
		t.Errorf("account %v", v)
	}
	if note := pyjson.Str(field(e, "account_note")); !strings.Contains(note, "emailAccount is empty") {
		t.Errorf("account_note %q", note)
	}
	if got := problemsOf(e); strings.Contains(got, "account_") {
		t.Errorf("an empty emailAccount is not claimed as a missing account: %s", got)
	}
}

func TestAuditAsksForTheAccountsOnlyWhenAnEmailRecipientExists(t *testing.T) {
	s := accountServer(t, "Relay", healthyAccount("Relay"))
	s.Station.OrdRoutes[1].Body = "Slot Path,Type\nslot:/Services/AlarmService/Console,alarm:ConsoleRecipient\n"
	callOK(t, s, "n4_list_alarm_classes", "audit", true)
	for _, ord := range sent(s) {
		if strings.Contains(ord, "OutgoingAccount") {
			t.Errorf("no email recipient, yet %s was sent", ord)
		}
	}
	off := accountServer(t, "Relay", healthyAccount("Relay"))
	e := mailEntry(t, callOK(t, off, "n4_list_alarm_classes"))
	if _, has := e.Get("account"); has || len(sent(off)) != 2 {
		t.Errorf("audit off: account %v, ORDs %q", field(e, "account"), sent(off))
	}
}
