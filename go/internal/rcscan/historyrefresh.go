package rcscan

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// history-no-refresh (WARN, issue #1356): a history chart queried once on open goes stale while the view stays open.
// A file that queries history -- a fetch( or fetchT( whose URL names history, or a call of a function or method whose
// name holds "history" (getHistory(, queryHistory(, api.history(); a declaration is no call) -- and has no timer
// (setInterval, setTimeout), no visibilitychange and no `hidden` anywhere in its JavaScript has no refresh path, so the
// open view never re-queries (types/dashboard.md Open detail view). One row per file, at its first query. Read by
// file: a service file (js/services/) only wraps the request and the view that calls it is judged where it calls, and a
// timer in another file than the query hides the row (a false negative). The row is WARN under every mode, as
// status-default-ok is; `rc-scan: allow history-no-refresh` on the query line waives it.

const historyID = "history-no-refresh"

const historyMsg = historyID + ": a history query with no timer, visibilitychange or document.hidden anywhere in the file" +
	" -- a chart queried once on open goes stale while the view stays open; re-query it on a timer (30 s) only while the" +
	" view is open and the tab is visible (types/dashboard.md Open detail view)"

// historyRows is the history-no-refresh row of one file, or none.
func historyRows(src *source) []lint.Finding {
	if src.ext == "css" || thirdParty(src.rc) || strings.HasPrefix(src.rc, "js/services/") {
		return nil
	}
	js := src.lines
	if src.ext == "html" {
		js = jssrc.HTMLScripts(js)
	}
	toks := jssrc.Tokens(js)
	query := -1
	for k, t := range toks {
		switch {
		case t.Kind == jssrc.Ident && (t.Text == "setInterval" || t.Text == "setTimeout" || t.Text == "hidden"),
			t.Kind == jssrc.String && t.Text == "visibilitychange":
			return nil
		case query < 0 && t.Kind == jssrc.Ident && k+1 < len(toks) && toks[k+1].Text == "(" && queriesHistory(toks, k):
			query = t.Line
		}
	}
	if query < 0 || allowedOn(src.lines[query], historyID) {
		return nil
	}
	return []lint.Finding{{Severity: lint.Warn, Path: src.rel, Line: query + 1, Msg: historyMsg}}
}

// queriesHistory: the call whose name is at toks[k] (followed by "(") is a history query.
func queriesHistory(toks []jssrc.Token, k int) bool {
	name := toks[k].Text
	if name == "fetch" || name == "fetchT" {
		return k+2 < len(toks) && (toks[k+2].Kind == jssrc.String || toks[k+2].Kind == jssrc.Template) &&
			strings.Contains(strings.ToLower(toks[k+2].Text), "history")
	}
	if !strings.Contains(strings.ToLower(name), "history") || k > 0 && toks[k-1].Text == "function" {
		return false
	}
	depth := 0
	for j := k + 1; j < len(toks); j++ { // a method declaration is name(...) {
		switch toks[j].Text {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return j+1 >= len(toks) || toks[j+1].Text != "{"
			}
		}
	}
	return true
}
