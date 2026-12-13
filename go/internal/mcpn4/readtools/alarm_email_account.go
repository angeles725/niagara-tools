package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The outgoing account behind an email recipient (#1214). For an email recipient the audit returned the
// account's name and checked the addresses; every place an alarm email is dropped is in the account: it
// may not exist, be disabled, have a full queue, have reached its daily cap (which also empties the
// queue) or keep its queue in memory, so a restart loses it (email-rt javax/baja/email/
// BOutgoingAccount.java:179, :189-195, :451-453, :472-477, :490, :500; BEmailRecipient.java:142-144;
// guide Alarms/EmailOutgoingAccount: Persistent "prevents lost email in the event the station stops").
// One select over email:OutgoingAccount, sent only when an email recipient exists, joined by account
// name. Fail closed: the select names its columns, and only those slots are read; hostname, account,
// password, the authenticator and every other slot never are. The two cause texts are quoted because they
// are allowlisted here. The column names are those of the slots above; no station was read for them.

const (
	emailRecipientType    = "email:EmailRecipient"
	outgoingAccountsQuery = "select slotPath, name, enabled, status, persistent, queueSize, maxQueueSize, numberSent, " +
		"maxSendablePerDay, numberDiscarded, lastDiscard.encodeToString, lastDiscardCause, pollrate, lastPollFailureCause " +
		"from email:OutgoingAccount"
	// accountNearFraction is the fill from which the daily cap and the queue are called near.
	accountNearFraction = 0.9
)

var accountFields = []string{"path", "name", "enabled", "status", "persistent", "queue_size", "max_queue_size", "number_sent",
	"max_sendable_per_day", "number_discarded", "last_discard", "last_discard_cause", "pollrate", "last_poll_failure_cause"}

// Problems and notes of the account check, as data.
const (
	probAccountNotFound = "account_not_found: emailAccount %q names no outgoing account"
	probAccountDisabled = "account_disabled: the outgoing account %q is disabled, so no alarm email is sent through it"
	probNotPersistent   = "not_persistent: the account %q keeps its queue in memory, so a station restart loses the queued alarm email"
	probDiscarding      = "discarding: the account %q discarded %d email(s), the last at %s: %s"
	probNearDailyCap    = "near_daily_cap: the account %q has sent %d of its %d emails a day; at the cap it drops new email and clears its queue"
	probQueueNearFull   = "queue_near_full: the account %q queues %d of %d emails; a full queue drops new email"
	probAccountUnread   = "account_unread: the outgoing account of the recipient was not read"
	noteAccountsUnread  = "the outgoing account list was not read (%s): the account is not known"
	noteNoAccountName   = "emailAccount is empty: there is no account to read"
	noteAccountsCut     = "the outgoing account list was cut at the row limit: an account named %q may be missing from it"
)

// addAccountAudit adds account (and account_note and a problem when it is null) to each email
// recipient of entries; the accounts are read once, and not at all without an email recipient.
func (t *Tools) addAccountAudit(entries []any, timeout int) {
	var mine []*pyjson.Object
	for _, e := range entries {
		if r := e.(*pyjson.Object); get(r, "type") == emailRecipientType {
			mine = append(mine, r)
		}
	}
	if len(mine) == 0 {
		return
	}
	columns, rows, capped, _, err := t.query(RootOrd, outgoingAccountsQuery, bql.DefaultMaxRows, timeout)
	var accounts []*pyjson.Object
	if err == nil {
		accounts, err = bql.ByPosition(columns, rows, accountFields)
	}
	for _, r := range mine {
		name := ""
		if s, _ := get(r, "settings").(*pyjson.Object); s != nil {
			name = strings.TrimSpace(pyjson.Str(get(s, "emailAccount")))
		}
		switch {
		case name == "":
			r.Set("account", nil)
			r.Set("account_note", noteNoAccountName)
		case err != nil:
			accountUnread(r, fmt.Sprintf(noteAccountsUnread, err))
		default:
			accountOf(r, name, accounts, capped)
		}
	}
}

// accountOf sets account of recipient r from the account named name.
func accountOf(r *pyjson.Object, name string, accounts []*pyjson.Object, capped bool) {
	var found *pyjson.Object
	for _, a := range accounts {
		if pyjson.Str(get(a, "name")) == name || lastSegment(slotPathOf(get(a, "path"))) == name {
			found = a
			break
		}
	}
	switch {
	case found == nil && capped:
		accountUnread(r, fmt.Sprintf(noteAccountsCut, name))
		return
	case found == nil:
		r.Set("account", obj("exists", false, "enabled", nil, "status", nil, "persistent", nil, "queue_size", nil,
			"max_queue_size", nil, "number_sent", nil, "max_sendable_per_day", nil, "number_discarded", nil,
			"last_discard", nil, "last_discard_cause", nil, "pollrate", nil, "last_poll_failure_cause", nil))
		addProblem(r, fmt.Sprintf(probAccountNotFound, name))
		return
	}
	queue, maxQueue := wholeOrNull(found, "queue_size"), wholeOrNull(found, "max_queue_size")
	sentToday, dailyCap, discarded := wholeOrNull(found, "number_sent"), wholeOrNull(found, "max_sendable_per_day"), wholeOrNull(found, "number_discarded")
	enabled, persistent := boolOrNull(cell(found, "enabled")), boolOrNull(cell(found, "persistent"))
	lastDiscard, cause := bql.IsoOrNull(cell(found, "last_discard")), textOrNull(cell(found, "last_discard_cause"))
	if s, ok := cause.(string); ok {
		cause = cutSetting(s)
	}
	pollFail := textOrNull(cell(found, "last_poll_failure_cause"))
	if s, ok := pollFail.(string); ok {
		pollFail = cutSetting(s)
	}
	r.Set("account", obj("exists", true, "enabled", enabled, "status", textOrNull(cell(found, "status")),
		"persistent", persistent, "queue_size", queue, "max_queue_size", maxQueue, "number_sent", sentToday,
		"max_sendable_per_day", dailyCap, "number_discarded", discarded, "last_discard", lastDiscard,
		"last_discard_cause", cause, "pollrate", textOrNull(cell(found, "pollrate")),
		"last_poll_failure_cause", pollFail))
	if enabled == false {
		addProblem(r, fmt.Sprintf(probAccountDisabled, name))
	}
	if persistent == false {
		addProblem(r, fmt.Sprintf(probNotPersistent, name))
	}
	if n, ok := discarded.(int); ok && n > 0 {
		when, text := "an unknown time", "no cause was given"
		if w, ok := lastDiscard.(string); ok {
			when = w
		}
		if c, ok := cause.(string); ok {
			text = c
		}
		addProblem(r, fmt.Sprintf(probDiscarding, name, n, when, text))
	}
	if n, limit, near := nearLimit(sentToday, dailyCap); near {
		addProblem(r, fmt.Sprintf(probNearDailyCap, name, n, limit))
	}
	if n, limit, near := nearLimit(queue, maxQueue); near {
		addProblem(r, fmt.Sprintf(probQueueNearFull, name, n, limit))
	}
}

// nearLimit is whether a figure is at accountNearFraction of its limit or more (both whole numbers, the limit above 0).
func nearLimit(n, limit any) (int, int, bool) {
	a, okA := n.(int)
	b, okB := limit.(int)
	return a, b, okA && okB && b > 0 && float64(a) >= accountNearFraction*float64(b)
}

// wholeOrNull is a cell as a whole number, null for any other text.
func wholeOrNull(row *pyjson.Object, key string) any {
	if n, err := strconv.Atoi(strings.TrimSpace(cell(row, key))); err == nil {
		return n
	}
	return nil
}

// accountUnread sets account null with its note and the problem that keeps the recipient out of the clean count.
func accountUnread(r *pyjson.Object, note string) {
	r.Set("account", nil)
	r.Set("account_note", note)
	addProblem(r, probAccountUnread)
}
