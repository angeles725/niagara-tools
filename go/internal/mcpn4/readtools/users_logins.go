package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The login records n4_users_audit reads from the SecurityHistory (moved out of users_audit.go).

// usersLogins reads the newest successful login of each user from the SecurityHistory; an
// unreadable history is a note, except an AuthError, which fails the call.
func (t *Tools) usersLogins() (loginView, string, error) {
	id, err := bql.ResolveHistoryId(bql.SecurityHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return loginView{}, fmt.Sprintf(noteNoLogins, bql.SecurityHistoryName, err.Error()), nil
	}
	ord, err := bql.ComposeFilteredHistoryOrd(id, "", bql.LoginRecordsQuery, bql.LoginWhere, bql.AuditOrder)
	if err == nil {
		var columns []string
		var rows []*pyjson.Object
		var truncated bool
		if columns, rows, truncated, _, err = t.fetchHistory(ord, usersLoginRecords, usersTimeout); err == nil {
			var keyed []*pyjson.Object
			if keyed, err = bql.ByPosition(columns, rows, []string{"timestamp", "user"}); err == nil {
				return loginsOf(id, keyed, truncated)
			}
		}
	}
	if e := unreadable(id, err); e == err {
		return loginView{}, "", err
	}
	return loginView{}, fmt.Sprintf(noteNoLogins, id, err.Error()), nil
}

// loginsOf is the login view of rows (newest first) and its note.
func loginsOf(id string, rows []*pyjson.Object, truncated bool) (loginView, string, error) {
	view, oldest := loginView{read: true, complete: !truncated, last: map[string]string{}}, ""
	for _, row := range rows {
		text, user := cell(row, "timestamp"), cell(row, "user")
		at, ok := bql.ParseAbsTime(text)
		if !ok {
			continue
		}
		if _, seen := view.last[user]; !seen {
			view.last[user] = text
		}
		view.oldest, oldest = at, text
	}
	view.since = oldest
	switch {
	case truncated:
		return view, fmt.Sprintf(notePartial, len(rows), oldest), nil
	case len(view.last) == 0:
		return view, fmt.Sprintf(noteNoRecords, id), nil
	}
	return view, "", nil
}
