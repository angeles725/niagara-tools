package arbitraryord

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// declaredAs reports whether name is declared with type typ in t's scope signature or a statement before t.
func (t *tracer) declaredAs(name, typ string) bool {
	if sig, ok := t.signature(); ok {
		for _, p := range sig.params {
			if p.name == name && p.typ == typ {
				return true
			}
		}
	}
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(typ) + `[[:space:]]+` + regexp.QuoteMeta(name) + `\b`)
	for i := t.scope.Start - 1; i <= t.line && i >= 0 && i < len(t.text); i++ {
		if re.MatchString(t.text[i]) {
			return true
		}
	}
	return false
}

type param struct{ typ, name string }

type signature struct {
	head   string // the declaration before its parameter list ("private static String safeSource")
	params []param
}

// signature is the declaration of t's scope: the lines up to its opening brace, read back from it.
func (t *tracer) signature() (signature, bool) {
	start := t.scope.Start - 1
	if start < 0 || start >= len(t.text) || t.scope.Name == "" {
		return signature{}, false
	}
	re := regexp.MustCompile(`^(.*\b` + regexp.QuoteMeta(t.scope.Name) + `)[[:space:]]*\(([^)]*)\)`)
	joined := ""
	for i := start; i >= 0 && i > start-5; i-- {
		joined = t.text[i] + " " + joined
		if m := re.FindStringSubmatch(strings.TrimSpace(joined)); m != nil {
			sig := signature{head: m[1]}
			for _, p := range splitArgs(m[2]) {
				f := strings.Fields(p)
				if len(f) >= 2 {
					sig.params = append(sig.params, param{typ: f[len(f)-2], name: f[len(f)-1]})
				}
			}
			return sig, true
		}
	}
	return signature{}, false
}

type callSite struct {
	at   *tracer
	args []string
}

// callsOf are the calls of method name in the file (its declaration left out), each with its arguments.
func (t *tracer) callsOf(name string) []callSite {
	re := regexp.MustCompile(`(^|[^A-Za-z0-9_.])` + regexp.QuoteMeta(name) + `[[:space:]]*\(`)
	var out []callSite
	for i, ln := range t.text {
		for _, loc := range re.FindAllStringIndex(ln, -1) {
			open := strings.IndexByte(ln[loc[0]:], '(') + loc[0]
			args, ok := balanced(ln, open)
			u, in := at(t.f, i)
			if !ok || !in || u.scope.Start == t.scope.Start {
				continue // the declaration (or a recursive call), or a call not on one line
			}
			out = append(out, callSite{at: u, args: splitArgs(args)})
		}
	}
	return out
}

// balanced is the text inside the parentheses opening at s[open], literal-aware, ok false when they do not
// close on the line.
func balanced(s string, open int) (string, bool) {
	b := javasrc.MaskLine(s)
	if end := javasrc.MatchByte(b, open, '(', ')'); end < len(b) {
		return s[open+1 : end], true
	}
	return "", false
}

// splitArgs splits an argument list at its top-level commas.
func splitArgs(s string) []string {
	b := javasrc.MaskLine(s)
	var out []string
	depth, from := 0, 0
	for i := 0; i < len(b); i++ {
		switch b[i] {
		case '(', '<', '[', '{':
			depth++
		case ')', '>', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[from:i]))
				from = i + 1
			}
		}
	}
	if strings.TrimSpace(s) != "" {
		out = append(out, strings.TrimSpace(s[from:]))
	}
	return out
}
