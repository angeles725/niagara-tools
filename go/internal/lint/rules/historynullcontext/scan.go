// The token scans of lint-history-null-context: request-serving code, the connections a method opens and the calls on them (the
// rule itself is in historynullcontext.go).

package historynullcontext

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

type row struct {
	line int
	msg  string
}

var servers = map[string]bool{"BWebServlet": true, "HttpServlet": true, "WebOp": true, "HttpServletRequest": true,
	"BIServerSideCallHandler": true, "NiagaraRpc": true}

// servesRequests: the file names a servlet, a WebOp, an RPC or a server-side call handler.
func servesRequests(toks []javasrc.Token) bool {
	for _, t := range toks {
		if t.Kind == javasrc.TokIdent && servers[t.Text] {
			return true
		}
	}
	return false
}

var edits = map[string]bool{"update": true, "clearAllRecords": true, "clearOldRecords": true, "deleteHistory": true, "deleteHistories": true}

// nullArg: the call whose ( is at open has one argument, null or (Context) null.
func nullArg(toks []javasrc.Token, open int) bool {
	args := linescan.ArgRanges(toks, open)
	if len(args) != 1 {
		return false
	}
	a := toks[args[0][0]:args[0][1]]
	return a[len(a)-1].Text == "null" && (len(a) == 1 || a[0].Text == "(")
}

// method reads the rows of one method body.
func method(toks []javasrc.Token, d javasrc.Decl) []row {
	var out []row
	conns := map[string]bool{} // the connections the method opened
	chained := map[int]bool{}  // the calls made on an open call itself: getDbConnection(cx).update(
	nullAt, edit := -1, ""
	readTested, classTested := false, false
	for k := d.Body[0]; k+1 < d.Body[1]; k++ {
		name := toks[k].Text
		if toks[k].Kind != javasrc.TokIdent {
			continue
		}
		switch {
		case conns[name] && toks[k-1].Text == "=" && toks[k+1].Text == ";": // an alias
			conns[toks[k-2].Text] = true
		case name == "hasOperatorRead":
			readTested = true
		case name == "check" && toks[k+1].Text == "(", name == "getPermissions" && toks[k+1].Text == "(":
			classTested = true
		case (name == "getDbConnection" || name == "getConnection") && toks[k+1].Text == "(":
			if v := assigned(toks, d.Body[0], k); v != "" {
				conns[v] = true
			}
			chained[linescan.CloseParen(toks, k+1)+2] = true
			if nullArg(toks, k+1) && nullAt < 0 {
				nullAt = toks[k].Line
			}
		// update( is a common name (a MessageDigest has one): it counts only on a connection
		case edits[name] && toks[k+1].Text == "(" && edit == "" && (name != "update" || chained[k] || onConnection(toks, k, conns)):
			edit = name
		case (name == "scan" || name == "timeQuery") && onConnection(toks, k, conns) && !readTested:
			out = append(out, row{toks[k].Line, readMsg(name)})
		case name == "getRelation" && toks[k+1].Text == "(" && !readTested && contextless(toks, k+1):
			out = append(out, row{toks[k].Line, readMsg(name)})
		case name == "ackAlarm" && !classTested && k > 0 && (toks[k+1].Text == "(" && toks[k-1].Kind != javasrc.TokIdent ||
			k >= 2 && toks[k-1].Text == "(" && toks[k-2].Text == "invoke"):
			out = append(out, row{toks[k].Line, "ack-no-class-check: ackAlarm in request-serving code with no check( or getPermissions( on an alarm class " +
				"before it: look up the record's class (default class if none) and test operator write before the ack"})
		}
	}
	if nullAt >= 0 && edit != "" {
		out = append(out, row{nullAt, "history-edit: " + d.Class + "." + d.Name + "() opens a history connection with a null Context and calls " + edit +
			"(): the edit is not audited (a clear is recorded with no user) and the permission check grants everything; pass the user's Context (the WebOp or cx) to getDbConnection"})
	}
	return out
}

// onConnection: the call at k is made on a connection the method opened, cast or not.
func onConnection(toks []javasrc.Token, k int, conns map[string]bool) bool {
	if k < 4 || toks[k-1].Text != "." {
		return false
	}
	cast := toks[k-2].Text == ")" && toks[k-4].Text == ")" // ((T)conn).
	return conns[toks[k-2].Text] || cast && conns[toks[k-3].Text]
}

func readMsg(call string) string {
	return "history-read: " + call + "() in request-serving code with no hasOperatorRead() test before it: passing the user's Context is not enough to " +
		"filter a read (a connection checks it only for delete, clear and rename); resolve the history and test history.getPermissions(op).hasOperatorRead(), " +
		"or read through getRelation(id, op)"
}

// assigned is the variable the call at k is assigned to (`name = ... getDbConnection(`), "" when there is none.
func assigned(toks []javasrc.Token, from, k int) string {
	for j := k - 1; j > from && toks[j].Text != ";" && toks[j].Text != "{" && toks[j].Text != "}"; j-- {
		if toks[j].Text == "=" && j > 0 && toks[j-1].Kind == javasrc.TokIdent && toks[j+1].Text != "=" && toks[j-1].Text != "=" {
			return toks[j-1].Text
		}
	}
	return ""
}

// contextless: the getRelation call whose ( is at open takes no Context: one argument, or two with a null last.
func contextless(toks []javasrc.Token, open int) bool {
	args := linescan.ArgRanges(toks, open)
	return len(args) <= 1 || len(args) == 2 && args[1][1]-args[1][0] == 1 && toks[args[1][0]].Text == "null"
}
