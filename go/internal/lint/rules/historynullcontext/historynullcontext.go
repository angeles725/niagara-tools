// Package historynullcontext is lint-history-null-context (issue #1209 and its comment, corpus B1471 §1471.3.2, §1471.3.4
// items 7 and 8; module-api-conformance §11g): code that serves a request and reaches the history or the alarm database in a
// way that skips the user's permission or audit. A history connection opened with a null Context can edit or delete records with
// no audit record, and a clear made through it is recorded without a user: update audits only when the connection's Context has a
// user (LocalDbConnection.java:105-128), doDeleteHistory writes Removed only for a non-null Context (:293-303), clearAllRecords and
// clearOldRecords write Clear with an empty user (:359-376, :400-417), and with no user the permission check grants everything
// (BLocalDbHistory.java:82-84). A Context on the connection does not filter a read: the connection checks it only for delete,
// clear and rename (:243-249, :344-349, :385-390); the filters are in the callers (BHistoryDatabase.getRelation drops a history
// without operator read, BHistoryDatabase.java:76-82; BHistoryChannel tests hasOperatorRead() per history, :285, :417).
// BAlarmService.ackAlarm has no Context overload and its handler checks no alarm class (BAlarmService.java:395, :989); the
// platform's consoles test operator write on the alarm class first. toolbelt/lint-history-null-context.sh is the wrapper and its
// header is the user-facing contract; the guide is types/security.md § 1.4.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. A method is
// judged when its file serves requests (it names BWebServlet, HttpServlet, WebOp, HttpServletRequest, BIServerSideCallHandler or
// @NiagaraRpc) or it is a do<Action> handler. Rows, WARN, one per call or method: history-edit (a null-Context connection and an
// update, clearAllRecords, clearOldRecords, deleteHistory or deleteHistories in the method; at the connection), history-read (a
// scan or timeQuery on a connection the method opened, or a getRelation with no Context or a null one, with no hasOperatorRead()
// earlier in the method; at the call) and ack-no-class-check (an ackAlarm call or invoke(ackAlarm, ...) with no check( or
// getPermissions( earlier in the method; at the call). A `// history-ctx-ok: <reason>` comment line directly above the line
// waives it; a marker with no reason, one further up and one that trails code do not.
//
// Limits: one method body, names only; a connection held in a field, a read through a helper and a check in another method
// are not followed.
package historynullcontext

import (
	"regexp"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-history-null-context"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-history-null-context.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`history-ctx-ok:[ \t]+\S`)

const waiver = ` or put "// history-ctx-ok: <reason>" on the line above (types/security.md § 1.4)`

// Check reports each row of a request-serving method.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	serves := servesRequests(toks)
	var out []lint.Finding
	for _, d := range javasrc.Decls(toks) {
		if !serves && !javasrc.IsDoName(d.Name) {
			continue
		}
		for _, r := range method(toks, d) {
			if !linescan.WaivedAbove(f, r.line, marker, false) {
				out = append(out, lint.Finding{Line: r.line + 1, Msg: r.msg + waiver})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out, nil
}
