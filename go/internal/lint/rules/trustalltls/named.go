package trustalltls

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// named are the always-true hostname verifiers a file declares and later passes by name: a variable or constant
// assigned a lambda or an anonymous class that only returns true, a method that only returns one, and a class whose
// verify() only returns true. A name is the simple name: Named.X, this.X and X are one.
type named struct {
	vars, methods, classes map[string]bool
}

// namedVerifiers reads the file's declarations. A variable counts only when every assignment to its name in the file
// is always-true, so a name that is also assigned a host-checking verifier is not flagged.
func namedVerifiers(toks []javasrc.Token, decls []javasrc.Decl) named {
	n := named{map[string]bool{}, map[string]bool{}, map[string]bool{}}
	every := map[string]bool{}
	for k := 1; k+2 < len(toks); k++ {
		if toks[k].Kind != javasrc.TokIdent || toks[k+1].Text != "=" || toks[k+2].Text == "=" ||
			strings.Contains("=!<>+-*/%&|^", toks[k-1].Text) {
			continue
		}
		end := linescan.StmtEnd(toks, k+2)
		rhs := toks[k+2 : max(k+2, end-1)]
		same, seen := every[toks[k].Text]
		every[toks[k].Text] = (same || !seen) && trueValue(rhs)
	}
	for name, all := range every {
		n.vars[name] = all
	}
	for _, d := range decls {
		switch {
		case d.Result == "HostnameVerifier" && returnsTrueVerifier(toks[d.Body[0]:d.Body[1]]):
			n.methods[d.Name] = true
		case d.Name == "verify" && !d.Anonymous && onlyReturnsTrue(toks[d.Body[0]:d.Body[1]]):
			n.classes[d.Class] = true
		}
	}
	return n
}

// returnsTrueVerifier: every return of the body itself (not one inside a lambda or a class in it) returns an
// always-true lambda or anonymous verifier.
func returnsTrueVerifier(body []javasrc.Token) bool {
	returns, depth := 0, 0
	for k, t := range body {
		switch t.Text {
		case "{", "(", "[":
			depth++
		case "}", ")", "]":
			depth--
		case "return":
			if depth > 0 {
				continue
			}
			returns++
			if !trueValue(body[k+1 : max(k+1, linescan.StmtEnd(body, k)-1)]) {
				return false
			}
		}
	}
	return returns > 0
}

// trueValue: the tokens are a lambda returning true or an anonymous HostnameVerifier that only returns true.
func trueValue(rhs []javasrc.Token) bool {
	for k, t := range rhs {
		lambda := t.Text == "-" && k+1 < len(rhs) && rhs[k+1].Text == ">"
		anon := t.Text == "HostnameVerifier" && k > 0 && rhs[k-1].Text == "new"
		if lambda || anon {
			return alwaysTrue(rhs, named{})
		}
	}
	return false
}

// reference: the argument is a name of a verifier the file declares as always-true: X, a.b.X, X(), or new X().
func (n named) reference(args []javasrc.Token) bool {
	k := len(args)
	switch {
	case k >= 3 && args[k-1].Text == ")" && args[k-2].Text == "(" && args[k-3].Kind == javasrc.TokIdent:
		if k >= 4 && args[k-4].Text == "new" {
			return n.classes[args[k-3].Text]
		}
		return n.methods[args[k-3].Text]
	case k >= 1 && args[k-1].Kind == javasrc.TokIdent && (k == 1 || args[k-2].Text == "."):
		return n.vars[args[k-1].Text]
	}
	return false
}
