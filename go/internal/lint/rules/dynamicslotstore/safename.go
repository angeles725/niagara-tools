package dynamicslotstore

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

var (
	intTypes = map[string]bool{"int": true, "long": true, "short": true, "byte": true}
	// headText opens a slot name with a letter; partText goes on with one.
	headText = regexp.MustCompile(`^"[A-Za-z][A-Za-z0-9_]*"$`)
	partText = regexp.MustCompile(`^"[A-Za-z0-9_]*"$`)
)

// integer: an int expression: numbers and names the file declares int, long, short or byte, with arithmetic and parentheses.
func integer(ts []javasrc.Token, types map[string]string) bool {
	found := false
	for _, t := range ts {
		switch {
		case t.Kind == javasrc.TokNumber || t.Kind == javasrc.TokIdent && intTypes[types[t.Text]]:
			found = true
		case t.Kind != javasrc.TokPunct || !strings.Contains("()+-*/%", t.Text):
			return false
		}
	}
	return found
}

// unwrap removes the parentheses around a whole expression.
func unwrap(ts []javasrc.Token) []javasrc.Token {
	for len(ts) > 2 && ts[0].Text == "(" && javasrc.CloseOf(ts, 0) == len(ts)-1 {
		ts = ts[1 : len(ts)-1]
	}
	return ts
}

// plusParts splits an expression at its top-level + signs.
func plusParts(ts []javasrc.Token) [][]javasrc.Token {
	var out [][]javasrc.Token
	depth, from := 0, 0
	for k, t := range ts {
		switch t.Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case "+":
			if depth == 0 {
				out, from = append(out, ts[from:k]), k+1
			}
		}
	}
	return append(out, ts[from:])
}

// safeName: a name that is legal whatever the data: a getTypeName() call, or a literal that starts with a letter (a constant,
// a getTypeName() call) followed by integer indexes and name-safe literals, with an index or a last "?" (the station then
// picks a free name).
func safeName(name []javasrc.Token, types map[string]string) bool {
	parts := plusParts(unwrap(name))
	head := parts[0]
	n := len(head)
	typeName := n >= 3 && head[n-3].Text == "getTypeName" && head[n-2].Text == "(" && head[n-1].Text == ")"
	if len(parts) == 1 {
		return typeName
	}
	if !typeName && !(n == 1 && headText.MatchString(head[0].Text)) && !(n > 0 && constant(head)) {
		return false
	}
	indexed := false
	for i, p := range parts[1:] {
		switch {
		case len(p) == 1 && (p[0].Text == `"?"` || p[0].Text == "'?'"):
			return i == len(parts)-2
		case integer(p, types):
			indexed = true
		case len(p) != 1 || !partText.MatchString(p[0].Text):
			return false
		}
	}
	return indexed
}
