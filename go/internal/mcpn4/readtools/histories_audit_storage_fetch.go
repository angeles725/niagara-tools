package readtools

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// extSelect reads the history extensions with the changeTolerance column (#1191). A station that
// refuses it (any failure but an AuthError) is asked the original 9-column select once more, so the
// audit never gets worse than before the column; the retry counts in requests, and
// storage.cov_zero_tolerance is then null with a note. query is the select that gave the answer
// or the last failure.
func (r *haRun) extSelect() (columns []string, raw, rows []*pyjson.Object, cut bool, query string, err error) {
	query = bql.HistoriesAuditExtQuery
	columns, raw, rows, cut, err = r.extRead(query)
	if err == nil {
		return
	}
	if _, fatal := r.t.sectionError(err); fatal != nil {
		return
	}
	r.storage.toleranceRefused = true
	query = bql.HistoriesAuditExtQueryBase
	columns, raw, rows, cut, err = r.extRead(query)
	return
}

// extRead is one extension select: the raw rows and the rows keyed by position.
func (r *haRun) extRead(query string) (columns []string, raw, rows []*pyjson.Object, cut bool, err error) {
	r.requests++
	columns, raw, cut, _, err = r.t.query(r.scope, query, r.maxHistories, r.timeout)
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, haExtFields)
	}
	return
}
