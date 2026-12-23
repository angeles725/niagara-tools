package servlet

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/servletwriteguard"
)

// handlerRows are the per-handler rows, in the awk's order for each doGet/doPost/service body: auth,
// unbounded-set, log-in-handler and api-response-headers. hasXCTO is the file-level X-Content-Type-Options
// flag. The first three are also read from the private methods the handler calls when its own body has no row.
func handlerRows(s scan, hasXCTO bool) []lint.Finding {
	var out []lint.Finding
	add := func(sev lint.Severity, check string, line int, msg string) {
		out = append(out, lint.Finding{Check: check, Severity: sev, Line: line, Msg: msg})
	}
	fromHelper := func(check string, at int) {
		if row, ok := s.helperRow(check, at); ok {
			out = append(out, row)
		}
	}
	for i, ln := range s.lines {
		if !handler.MatchString(ln) {
			continue
		}
		body, end := block(s.lines, i)
		if unchecked(s.writes, i+1, end+1) {
			add(lint.Fail, "auth", i+1, msgAuth)
		} else {
			fromHelper("auth", i)
		}
		if typedSet.MatchString(body) && !clamp.MatchString(body) {
			add(lint.Unset, "unbounded-set", i+1, msgUnbound)
		} else {
			fromHelper("unbounded-set", i)
		}
		if strings.Contains(body, "LOG.info(") {
			add(lint.Unset, "log-in-handler", i+1, msgLog)
		} else {
			fromHelper("log-in-handler", i)
		}
		if respWrite.MatchString(body) && !hasXCTO {
			add(lint.Info, "api-response-headers", i+1, msgHeaders)
		}
	}
	return out
}

// unchecked reports whether a write on the 1-based lines from..to has no permission check that stops the
// request first: of what it writes, or of the user's global permissions.
func unchecked(writes []servletwriteguard.Write, from, to int) bool {
	for _, w := range writes {
		if w.Line >= from && w.Line <= to && !w.Target && !w.User {
			return true
		}
	}
	return false
}

// identityRows is one identity-from-request row (WARN, issue #1264) per line that uses getRemoteUser() as a
// value in a method that has a WebOp in scope, a parameter or a name in its body: the WebOp is the request's
// Context and carries the BUser, while the container name is SlotPath-escaped and needs a second lookup.
// Using it only as an authenticated-or-not test (== null, != null, on either side) is clean; a method with no
// WebOp (a plain servlet filter) is out of scope.
func identityRows(toks []javasrc.Token, decls []javasrc.Decl) []lint.Finding {
	var out []lint.Finding
	seen := map[int]bool{}
	for _, d := range decls {
		if !hasWebOp(toks, d) {
			continue
		}
		for k := d.Body[0]; k+2 < d.Body[1]; k++ {
			if toks[k].Text != "getRemoteUser" || toks[k+1].Text != "(" || toks[k+2].Text != ")" ||
				seen[toks[k].Line] || nullTest(toks, k) {
				continue
			}
			seen[toks[k].Line] = true
			out = append(out, lint.Finding{Check: "identity-from-request", Severity: lint.Unset, Line: toks[k].Line + 1, Msg: msgIdentity})
		}
	}
	return out
}

// hasWebOp reports whether declaration d takes a WebOp or names the type in its body.
func hasWebOp(toks []javasrc.Token, d javasrc.Decl) bool {
	for _, p := range d.Params {
		if p == "WebOp" {
			return true
		}
	}
	for k := d.Body[0]; k < d.Body[1]; k++ {
		if toks[k].Kind == javasrc.TokIdent && toks[k].Text == "WebOp" {
			return true
		}
	}
	return false
}

// nullTest reports whether the getRemoteUser call at token k is no value: only compared with null (`== null`
// or `!= null` after it, or `null ==` / `null !=` before its receiver chain), or a statement of its own that
// drops the result (`op.getRemoteUser();`).
func nullTest(toks []javasrc.Token, k int) bool {
	if a := k + 3; a+2 < len(toks) && toks[a+1].Text == "=" && (toks[a].Text == "=" || toks[a].Text == "!") && toks[a+2].Text == "null" {
		return true
	}
	j := k - 1
	for j >= 0 {
		switch {
		case toks[j].Kind == javasrc.TokIdent || toks[j].Text == ".":
			j--
		case toks[j].Text == ")":
			for depth := 0; j >= 0; j-- {
				if toks[j].Text == ")" {
					depth++
				} else if toks[j].Text == "(" {
					if depth--; depth == 0 {
						j--
						break
					}
				}
			}
		case toks[j].Text == ";" || toks[j].Text == "{" || toks[j].Text == "}":
			return toks[j+1].Text != "return" // a statement that drops the name; `return name` hands it on
		default:
			return j >= 2 && toks[j].Text == "=" && (toks[j-1].Text == "=" || toks[j-1].Text == "!") && toks[j-2].Text == "null"
		}
	}
	return false
}
