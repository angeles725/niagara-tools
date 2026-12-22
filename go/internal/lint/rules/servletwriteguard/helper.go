package servletwriteguard

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

const (
	// helperName is the template's write gate on the target (types/servlet-write.md).
	helperName = "requireTargetWrite"
	// userHelper is the dashboard's gate on the user's global permission (types/dashboard.md DWS1).
	userHelper = "checkCanWrite"
)

// trust is the gate helpers whose call counts as a check: not declared in this file (the lint reads one file,
// so a helper elsewhere is trusted by name), or declared so that it can answer yes only after a check, of its
// first parameter for requireTargetWrite.
func (a *analysis) trust(decls []javasrc.Decl) map[string]bool {
	out := map[string]bool{helperName: true, userHelper: true}
	for _, d := range decls {
		if d.Name != helperName && d.Name != userHelper {
			continue
		}
		h := &analysis{toks: a.toks, al: a.al, contextless: a.contextless}
		h.scan(d.Body)
		param := firstParam(a.toks, d.Body[0])
		good := func(p proven) bool { return p[perm{on: param}] || d.Name == userHelper && len(p) > 0 }
		for i := d.Body[0]; i < d.Body[1]; i++ {
			if a.toks[i].Text != "return" {
				continue
			}
			end := h.exprEnd(i + 1)
			if linescan.Render(a.toks[i+1:end]) != "false" && !h.passed(i, good) && !good(h.cond(i+1, end, true)) {
				out[d.Name] = false
			}
		}
	}
	return out
}

// params are the "(" and ")" of the parameter list of the method whose body starts at body, or 0, 0.
func params(toks []javasrc.Token, body int) (int, int) {
	depth, closing := 0, 0
	for j := body - 1; j > 0; j-- {
		switch toks[j].Text {
		case ")":
			if depth == 0 {
				closing = j
			}
			depth++
		case "(":
			if depth--; depth == 0 {
				return j, closing
			}
		}
	}
	return 0, 0
}

// firstParam is the name of the first parameter of the method whose body starts at body, or "".
func firstParam(toks []javasrc.Token, body int) string {
	if open, _ := params(toks, body); open > 0 {
		if args := linescan.ArgRanges(toks, open); len(args) > 0 {
			return toks[args[0][1]-1].Text
		}
	}
	return ""
}

// requests are the bodies of the methods that take the request.
func requests(toks []javasrc.Token, decls []javasrc.Decl) [][2]int {
	var out [][2]int
	for _, d := range decls {
		open, closing := params(toks, d.Body[0])
		for _, t := range toks[open:closing] {
			if t.Text == "WebOp" || t.Text == "HttpServletRequest" {
				out = append(out, d.Body)
				break
			}
		}
	}
	return out
}
