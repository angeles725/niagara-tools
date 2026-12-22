package vacuoustests

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// vacuous is one flagged test method: Class.method, its file and 1-based line, its check and the row text.
type vacuous struct {
	name, path string
	line       int
	check, why string
}

const (
	whyTrivial = "its only assertions are trivially true, so it cannot fail"
	whyNone    = "no assertion (assert*, verify*, expect*, fail, an asserting helper, expected exceptions), so it cannot fail"
)

// flagged judges every indexed method that carries a method-level @Test.
func (idx *index) flagged() ([]vacuous, error) {
	var out []vacuous
	for _, m := range idx.methods {
		k, d := m.owner, m.d
		at := nameAt(k.toks, k.c.Body[0], d)
		if at < 0 {
			return out, fmt.Errorf("cannot scan %s:%d: cannot find the declaration of %s.%s", k.path, d.Line+1, k.c.Name, d.Name)
		}
		test, expects := testAnnotation(k.toks, at)
		if !test {
			continue
		}
		v := vacuous{name: d.Class + "." + d.Name, path: k.path, line: d.Line + 1}
		body := k.toks[d.Body[0]:d.Body[1]]
		if skip := skipFirst(body); skip != "" {
			v.check, v.why = "always-skipped", "its first statement always skips it ("+skip+"), so it never runs"
			out = append(out, v)
			continue
		}
		if expects {
			continue
		}
		switch real, trivial := assertions(body, idx.scope(k)); {
		case real > 0:
			continue
		case trivial > 0:
			v.check, v.why = "trivially-true", whyTrivial
		default:
			v.check, v.why = "no-assertion", whyNone
		}
		out = append(out, v)
	}
	return out, nil
}

// nameAt is the index of the name token of method d, searched back from its body to the class body's first token
// (from, included: an enum constant with a body or a constructor can be the first member), -1 when not found.
func nameAt(toks []javasrc.Token, from int, d javasrc.Decl) int {
	for i := d.Body[0] - 1; i >= from; i-- {
		if t := toks[i]; t.Kind == javasrc.TokIdent && t.Text == d.Name && t.Line == d.Line && toks[i+1].Text == "(" {
			return i
		}
	}
	return -1
}

// testAnnotation reads the annotations and modifiers before the method name token at: whether one is @Test (any
// qualifier) and whether that @Test sets expectedExceptions (TestNG) or expected (JUnit 4).
func testAnnotation(toks []javasrc.Token, at int) (test, expects bool) {
	var args []javasrc.Token // the arguments of the last ")...(" walked over
	for i := at - 1; i >= 0; {
		t := toks[i]
		switch {
		case t.Text == ")" || t.Text == ">" || t.Text == "]":
			open := javasrc.OpenOf(toks, i)
			if open < 0 {
				return test, expects
			}
			args = nil
			if t.Text == ")" {
				args = toks[open+1 : i]
			}
			i = open - 1
		case t.Kind == javasrc.TokIdent:
			j := i // the first identifier of a qualified name a.b.Name
			for j >= 2 && toks[j-1].Text == "." && toks[j-2].Kind == javasrc.TokIdent {
				j -= 2
			}
			if j >= 1 && toks[j-1].Text == "@" {
				if t.Text == "Test" {
					test, expects = true, hasAttr(args, "expectedExceptions") || hasAttr(args, "expected")
				}
				j--
			}
			args = nil
			i = j - 1
		default:
			return test, expects // the end of the previous member
		}
	}
	return test, expects
}

// hasAttr says whether an annotation's top-level arguments set name = ....
func hasAttr(args []javasrc.Token, name string) bool {
	depth := 0
	for k, t := range args {
		switch t.Text {
		case "(", "{", "[":
			depth++
		case ")", "}", "]":
			depth--
		case name:
			if depth == 0 && k+1 < len(args) && args[k+1].Text == "=" {
				return true
			}
		}
	}
	return false
}
