package javasrc

import "strings"

// Class is one named class, interface, enum or record declaration found by Classes in a token stream.
type Class struct {
	Kind    string // "class", "interface", "enum" or "record"
	Name    string // the simple name
	Extends string // a class's superclass, simple name (a qualified name's last part, type arguments dropped); "" when none
	Super   string // the same superclass as written, qualified or not
	Line    int    // the 0-based line of the name token
	At      int    // the token index of its kind keyword
	Body    [2]int // the body's token range [Body[0], Body[1]): inside its braces
}

// Classes finds every named type declaration in source order, nested ones included. A class literal
// (A.class) and an anonymous class are not declarations; "extends" of an interface is not a superclass.
func Classes(toks []Token) []Class {
	var out []Class
	for k := 0; k+1 < len(toks); k++ {
		t := toks[k]
		if t.Kind != TokIdent || !classKeyword[t.Text] || toks[k+1].Kind != TokIdent || (k > 0 && toks[k-1].Text == ".") {
			continue
		}
		c := Class{Kind: t.Text, Name: toks[k+1].Text, Line: toks[k+1].Line, At: k}
		angle, paren, j := 0, 0, k+2
		for ; j < len(toks); j++ {
			switch s := toks[j].Text; {
			case s == "<":
				angle++
			case s == ">":
				angle--
			case s == "(":
				paren++
			case s == ")":
				paren--
			case s == "extends" && angle == 0 && paren == 0 && c.Kind == "class":
				c.Super = qualifiedName(toks, j+1)
				c.Extends = c.Super[strings.LastIndexByte(c.Super, '.')+1:]
			}
			if angle == 0 && paren == 0 && (toks[j].Text == "{" || toks[j].Text == ";") {
				break
			}
		}
		if j >= len(toks) || toks[j].Text != "{" {
			continue
		}
		c.Body = [2]int{j + 1, CloseOf(toks, j)}
		out = append(out, c)
	}
	return out
}

// Annotated reports whether an annotation named name (its last identifier, so @a.b.Name too) stands among
// the modifiers and annotations before c's kind keyword (see Head).
func Annotated(toks []Token, c Class, name string) bool {
	found := false
	Head(toks, c, func(i int) {
		found = found || toks[i].Text == name && i > 0 && (toks[i-1].Text == "@" || toks[i-1].Text == ".")
	})
	return found
}

// Descendants is the set of class names among classes whose superclass chain, followed through classes, reaches
// one of bases (simple names). Names are simple, so two classes of one name in different packages are one.
func Descendants(classes []Class, bases ...string) map[string]bool {
	parent := map[string]string{}
	for _, c := range classes {
		if c.Extends != "" {
			parent[c.Name] = c.Extends
		}
	}
	want := map[string]bool{}
	for _, b := range bases {
		want[b] = true
	}
	out := map[string]bool{}
	for name := range parent {
		seen := map[string]bool{}
		for p, ok := parent[name]; ok && !seen[p]; p, ok = parent[p] {
			if want[p] {
				out[name] = true
				break
			}
			seen[p] = true
		}
	}
	return out
}

// Implemented is the simple names after `implements` in c's header, a qualified name by its last part.
func Implemented(toks []Token, c Class) []string {
	var out []string
	in := false
	for k := c.At; k < c.Body[0]-1 && k < len(toks); k++ {
		switch {
		case toks[k].Text == "implements":
			in = true
		case in && toks[k].Kind == TokIdent && (k+1 >= len(toks) || toks[k+1].Text != "."):
			out = append(out, toks[k].Text)
		}
	}
	return out
}
