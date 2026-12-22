package readtools

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

var (
	// queryTokenRe finds the parts of a query text that may hold no slot name: a quoted string, with
	// the comparison before a double-quoted one, and the queried type.
	queryTokenRe = regexp.MustCompile(`'(?:[^']|'')*'|(?:(?:[=<>]|(?i:\blike))\s*)?"(?:[^"\\]|\\.)*"|(?i:\bfrom[\s\p{Z}]+\w+:\w+)`)
	queryNameRe  = regexp.MustCompile(`[\p{L}\p{N}_$]+`)
)

// refuseSecretQuery refuses a query that names a secret slot, in its select list, where or order by:
// what it reads or compares shows the secret. The station decodes $xx, so both forms are read.
func refuseSecretQuery(q string) error {
	decoded, _ := bql.DecodeForBql(q) // the query check refused a malformed escape
	for _, text := range []string{decoded, q} {
		for _, name := range queryNameRe.FindAllString(queryTokenRe.ReplaceAllStringFunc(text, withoutData), -1) {
			if box.SecretSlot(name, nil) {
				return toolError("the query names %q, a secret slot, which no tool reads: take it out of the query", name)
			}
		}
	}
	return nil
}

// withoutData drops a token of queryTokenRe, but a double-quoted one with no comparison before it:
// BQL quotes a slot name so (select "in").
func withoutData(token string) string {
	if strings.HasPrefix(token, `"`) {
		return token
	}
	return " "
}

// composeCallerQuery is bql.ComposeBaseOrd for the query a caller wrote.
func composeCallerQuery(base, query any) (string, error) {
	ord, err := bql.ComposeBaseOrd(base, query)
	if q, ok := query.(string); ok && err == nil {
		err = refuseSecretQuery(q)
	}
	return ord, err
}

// maskSecretColumns masks each column whose header names a secret ("Device Password"): all that tells
// what a "select *" reads. A localized station's header can escape it.
func maskSecretColumns(columns []string, rows []*pyjson.Object) {
	for _, column := range columns {
		if !box.SecretSlot(column, nil) {
			continue
		}
		for _, row := range rows {
			if v, ok := row.Get(column); ok && v != "" {
				row.Set(column, box.Masked)
			}
		}
	}
}
