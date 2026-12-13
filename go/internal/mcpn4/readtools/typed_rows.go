package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The two helpers the type-audit tools share: one BQL per type read below a station ORD, and the
// {status, count, items, more} reply of a list of findings.

// typedRows is `select <slots> from <typ>` below scope (a station ORD such as station:|slot:/):
// each row keyed by the slot names in the order they were selected, and whether the row cap cut the
// list. A type the station answers with no rows is no rows; one it refuses is the error.
func (t *Tools) typedRows(scope, typ string, slots ...string) ([]*pyjson.Object, bool, error) {
	query := "select " + strings.Join(slots, ", ") + " from " + typ
	columns, raw, cut, _, err := t.query(scope, query, bql.MaxRowsLimit, 60)
	if err != nil {
		return nil, false, err
	}
	rows, err := bql.ByPosition(columns, raw, slots)
	return rows, cut, err
}

// itemGroup is the reply of a list read in full: its count, the first limit items and whether more
// were left out. cut says the row cap of the read cut the list, so the count is a lower bound.
func itemGroup(items []*pyjson.Object, limit int, cut bool) *pyjson.Object {
	shown := items
	if len(shown) > limit {
		shown = shown[:limit]
	}
	out := obj("status", "ok", "count", len(items), "items", list(shown), "more", len(items) > limit)
	if cut {
		out.Set("truncated", true)
	}
	return out
}

// typedUnion is the rows of several types of one group, each row once (by slotPath) with the type that
// answered it in "type". A type the station refuses is named in failed with the reason of the last one; cut says
// a row cap cut a list.
type typedUnion struct {
	rows   []*pyjson.Object
	failed []any
	reason string
	cut    bool
}

// all says no type was read.
func (u *typedUnion) all(types []string) bool { return len(u.failed) == len(types) }

// typedUnion reads every type with typedRows. An authentication failure fails the call; any other refusal
// leaves that type unread and the others read.
func (t *Tools) typedUnion(scope string, types []string, slots ...string) (*typedUnion, error) {
	u, seen := &typedUnion{}, map[string]bool{}
	for _, typ := range types {
		rows, cut, err := t.typedRows(scope, typ, append([]string{"slotPath"}, slots...)...)
		if err != nil {
			section, fatal := t.failed(err)
			if fatal != nil {
				return nil, fatal
			}
			u.failed, u.reason = append(u.failed, typ), pyjson.Str(lookup(section, "reason"))
			continue
		}
		u.cut = u.cut || cut
		for _, row := range rows {
			if path := cellText(row, "slotPath"); !seen[path] {
				seen[path] = true
				row.Set("type", typ)
				u.rows = append(u.rows, row)
			}
		}
	}
	return u, nil
}
