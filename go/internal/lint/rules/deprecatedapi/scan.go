// The token scan of lint-deprecated-api: which names a file resolves to which classes, and which uses hit an entry (the rule itself is in
// deprecatedapi.go).

package deprecatedapi

import (
	"bytes"
	"io"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// use is one use of a deprecated API: its 0-based line and the entry; unsure when the file cannot tell it from another
// overload.
type use struct {
	line   int
	e      entry
	unsure bool
}

// scan lists the uses of a file that hit an entry of l, in token order, one per line and entry.
func scan(f *javasrc.File, l *list) []use {
	toks := javasrc.Tokens(f.Stripped())
	r := &resolver{l: l, explicit: map[string]string{}, own: map[string]string{}, declared: linescan.Declared(toks)}
	var out []use
	seen := map[string]bool{}
	put := func(u use) {
		if k := u.e.kind + "\t" + u.e.member + "\t" + string(rune(u.line)); !seen[k] {
			seen[k] = true
			out = append(out, u)
		}
	}
	add := func(line int, e entry) { put(use{line: line, e: e}) }
	call := func(open int, classes []string, name string, line int) {
		if e, f := r.member(toks, open, classes, name); f != no {
			put(use{line, e, f == unsure})
		}
	}
	for k := 0; k+1 < len(toks); k++ {
		switch {
		case toks[k].Text == "package" && (k == 0 || toks[k-1].Text != "."):
			r.pkg, _ = dotted(toks, k+1)
		case toks[k].Text == "import" && (k == 0 || toks[k-1].Text != "."):
			r.imports(toks, k, l, add)
		}
	}
	for _, c := range javasrc.Classes(toks) {
		r.own[c.Name] = c.Extends
	}
	decls := javasrc.Decls(toks)
	for k := 1; k+1 < len(toks); k++ {
		t := toks[k]
		if t.Kind != javasrc.TokIdent {
			continue
		}
		switch {
		case toks[k-1].Text == "new" && toks[k+1].Text != ".":
			if open := afterGenerics(toks, k+1); open > 0 && toks[open].Text == "(" {
				call(open, r.chain(t.Text), "<init>", toks[k].Line)
			}
		case toks[k-1].Text == "." && k >= 2:
			if recv := receiver(toks, k-2); recv != "" {
				if toks[k+1].Text == "(" {
					if recv == "this" && overrides(toks, decls, k) {
						continue
					}
					call(k+1, r.receiver(recv, decls, k), t.Text, t.Line)
				} else {
					r.field(r.receiver(recv, decls, k), t.Text, add, t.Line)
				}
			}
		case toks[k+1].Text == "(" && bareCall(toks, k):
			if d := enclosing(decls, k); d >= 0 && !overrides(toks, decls, k) {
				call(k+1, r.chain(decls[d].Class), t.Text, t.Line)
			}
		}
	}
	return out
}

// imports reads the import at k: a deprecated type is a use, a wildcard or an explicit import feeds the resolver.
func (r *resolver) imports(toks []javasrc.Token, k int, l *list, add func(int, entry)) {
	j := k + 1
	static := toks[j].Text == "static"
	if static {
		j++
	}
	name, end := dotted(toks, j)
	if name == "" {
		return
	}
	if end < len(toks) && toks[end].Text == "." && end+1 < len(toks) && toks[end+1].Text == "*" {
		if !static {
			r.wild = append(r.wild, name)
		}
		return
	}
	simple := name[strings.LastIndexByte(name, '.')+1:]
	if !static {
		r.explicit[simple] = name
		if e, ok := l.types[name]; ok {
			add(toks[k].Line, e)
		}
		return
	}
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		for _, e := range l.members[name[:i]][simple] {
			add(toks[k].Line, e)
			break
		}
	}
}

// dotted reads the dotted name that starts at toks[j] and the index after it.
func dotted(toks []javasrc.Token, j int) (string, int) {
	var b strings.Builder
	for ; j < len(toks) && toks[j].Kind == javasrc.TokIdent; j++ {
		b.WriteString(toks[j].Text)
		if j+2 < len(toks) && toks[j+1].Text == "." && toks[j+2].Kind == javasrc.TokIdent {
			b.WriteByte('.')
			j++
			continue
		}
		return b.String(), j + 1
	}
	return b.String(), j
}

// afterGenerics is the index of the token after a type's generic arguments that start at toks[j] (j itself when there are none).
func afterGenerics(toks []javasrc.Token, j int) int {
	if toks[j].Text != "<" {
		return j
	}
	for depth := 0; j < len(toks); j++ {
		switch toks[j].Text {
		case "<":
			depth++
		case ">":
			if depth--; depth == 0 {
				return j + 1
			}
		}
	}
	return -1
}

// receiver is the name that stands before a "." at toks[k]: an identifier, "" for a call result or anything else.
func receiver(toks []javasrc.Token, k int) string {
	if toks[k].Kind != javasrc.TokIdent {
		return ""
	}
	return toks[k].Text
}

// bareCall: the call at k has no receiver and is no declaration (a type or generic closer stands before a declared name).
func bareCall(toks []javasrc.Token, k int) bool {
	p := toks[k-1]
	return p.Kind == javasrc.TokPunct && p.Text != ">" && p.Text != "]" && p.Text != "." || p.Kind == javasrc.TokIdent && (p.Text == "return" || p.Text == "else" || p.Text == "throw")
}
