// The token scans of lint-poll-no-ping: the poll classes, the pings of a file and the block each readFail( sits in (the rule
// itself is in pollnoping.go).

package pollnoping

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// pollable: c implements BIPollable.
func pollable(toks []javasrc.Token, c javasrc.Class) bool {
	in := false
	for k := c.At; k < c.Body[0]-1 && k < len(toks); k++ {
		switch {
		case toks[k].Text == "implements":
			in = true
		case in && toks[k].Text == "BIPollable":
			return true
		}
	}
	return false
}

// pings: the file calls pingFail( or ping() outside a method named doPing.
func pings(p parsed) bool {
	var skip [][2]int
	for _, d := range javasrc.Decls(p.toks) {
		if d.Name == "doPing" {
			skip = append(skip, d.Body)
		}
	}
	for k, t := range p.toks {
		if t.Kind != javasrc.TokIdent || k+1 >= len(p.toks) || p.toks[k+1].Text != "(" || !isCall(p.toks, k) {
			continue
		}
		if t.Text == "pingFail" || t.Text == "ping" && k+2 < len(p.toks) && p.toks[k+2].Text == ")" {
			inside := false
			for _, s := range skip {
				inside = inside || s[0] <= k && k < s[1]
			}
			if !inside {
				return true
			}
		}
	}
	return false
}

// isCall: the identifier at k is a call, not a declaration (`void ping(`): it follows a ., a ; { } ) or the start.
func isCall(toks []javasrc.Token, k int) bool {
	if k == 0 {
		return true
	}
	return strings.Contains(".;{})", toks[k-1].Text) && len(toks[k-1].Text) == 1
}

type site struct {
	line  int
	where string
}

// ioTypes are the exception types of an I/O failure besides every type whose name holds Timeout.
var ioTypes = map[string]bool{"IOException": true, "InterruptedIOException": true, "SocketException": true, "ConnectException": true,
	"UnknownHostException": true, "EOFException": true, "TransactionException": true, "UncheckedIOException": true}

// failsOnTimeout lists each readFail( call in c's body that sits in a timeout or I/O catch or a null-response branch.
func failsOnTimeout(toks []javasrc.Token, c javasrc.Class) []site {
	var out []site
	var stack []int // the token index of each open { around the cursor
	for k := c.Body[0]; k < c.Body[1] && k < len(toks); k++ {
		switch toks[k].Text {
		case "{":
			stack = append(stack, k)
		case "}":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case "readFail":
			if k+1 < len(toks) && toks[k+1].Text == "(" && isCall(toks, k) {
				if where := enclosing(toks, stack); where != "" {
					out = append(out, site{toks[k].Line, where})
				}
			}
		}
	}
	return out
}

// enclosing names the first block around the cursor that is a timeout or I/O catch or a null-response branch.
func enclosing(toks []javasrc.Token, stack []int) string {
	for i := len(stack) - 1; i >= 0; i-- {
		b := stack[i]
		if b < 1 {
			continue
		}
		switch {
		case toks[b-1].Text == ")":
			open := matchOpen(toks, b-1)
			switch {
			case open >= 1 && toks[open-1].Text == "catch" && timeoutType(toks[open+1:b-1]):
				return "in the catch of a timeout or I/O exception"
			case open >= 1 && toks[open-1].Text == "if" && nullTest(toks[open+1:b-1], "="):
				return "in the branch for a null response"
			}
		case toks[b-1].Text == "else" && b >= 2 && toks[b-2].Text == "}":
			// the else of the if whose block closed just before: `if (x != null) { ... } else {`
			if open := matchOpenBrace(toks, b-2); open >= 1 && toks[open-1].Text == ")" {
				if o := matchOpen(toks, open-1); o >= 1 && toks[o-1].Text == "if" && nullTest(toks[o+1:open-1], "!") {
					return "in the branch for a null response"
				}
			}
		}
	}
	return ""
}

// timeoutType: the catch parameter list holds a timeout or I/O exception type.
func timeoutType(param []javasrc.Token) bool {
	for _, t := range param {
		if t.Kind == javasrc.TokIdent && (strings.Contains(t.Text, "Timeout") || ioTypes[t.Text]) {
			return true
		}
	}
	return false
}

// nullTest: cond compares with null using op: `== null` / `null ==` for "=", `!= null` / `null !=` for "!".
func nullTest(cond []javasrc.Token, op string) bool {
	for k := 0; k+2 < len(cond); k++ {
		if cond[k].Text == op && cond[k+1].Text == "=" && (k+2 < len(cond) && cond[k+2].Text == "null" || k > 0 && cond[k-1].Text == "null") {
			return true
		}
	}
	return false
}

// matchOpen is the index of the ( that the ) at close closes, or -1.
func matchOpen(toks []javasrc.Token, close int) int {
	depth := 0
	for k := close; k >= 0; k-- {
		switch toks[k].Text {
		case ")":
			depth++
		case "(":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return -1
}

// matchOpenBrace is the index of the { that the } at close closes, or -1.
func matchOpenBrace(toks []javasrc.Token, close int) int {
	depth := 0
	for k := close; k >= 0; k-- {
		switch toks[k].Text {
		case "}":
			depth++
		case "{":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return -1
}
