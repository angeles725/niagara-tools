package jssrc

// BindKind is how a Binding introduces its name.
type BindKind int

// The binding kinds.
const (
	Decl   BindKind = iota // a const / let / var declarator (Init is its initializer, empty without one)
	Param                  // a function or arrow parameter (Fn and Index locate it)
	Of                     // the name of a for (const|let|var <name> of <expr>) loop (Init is <expr>)
	opaque                 // a name declared in a form that does not tell its value: it only hides an outer one
)

// Binding is one name a declaration introduces, with the token range it is visible in. It is lexical scope
// read from tokens, not a parser: a declarator is visible from its name to the end of the innermost enclosing
// { } (var is treated as block scoped and nothing is hoisted), a parameter in its function's body, a for-of name
// in its loop body. A destructured or rest name, and a parameter of a method or a catch, only hides an outer one.
type Binding struct {
	Name     string
	Kind     BindKind
	Const    bool   // declared const (Decl, Of)
	At       int    // the name's token index
	From, To int    // the tokens [From, To) the name refers to this binding in
	Init     [2]int // Decl: the initializer's token range; Of: the iterated expression's
	Fn       int    // Param: the index of the token its function starts with ("function", the "(" or the name of an arrow)
	Index    int    // Param: its position in the parameter list
}

// Bindings returns every binding of toks in token order; match is Match(toks).
func Bindings(toks []Token, match []int) []Binding {
	open := make([]int, len(toks)) // the opener of each closing bracket
	for i, m := range match {
		if m >= 0 && m < len(toks) {
			open[m] = i
		}
	}
	var out []Binding
	var braces []int
	blockEnd := func() int {
		if n := len(braces); n > 0 {
			return match[braces[n-1]]
		}
		return len(toks)
	}
	is := func(i int, text string) bool { return at(toks, i, text) }
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.Kind == Punct && t.Text == "{":
			braces = append(braces, i)
		case t.Kind == Punct && t.Text == "}":
			if n := len(braces); n > 0 {
				braces = braces[:n-1]
			}
		case t.Kind == Ident && (t.Text == "const" || t.Text == "let" || t.Text == "var"):
			if bs, ok := forOf(toks, match, i); ok {
				out = append(out, bs...)
			} else {
				out = append(out, declarators(toks, match, i, blockEnd())...)
			}
		case t.Kind == Ident && t.Text == "function":
			p := i + 1
			if p < len(toks) && toks[p].Kind == Ident {
				p++
			}
			if is(p, "(") && match[p] < len(toks) && is(match[p]+1, "{") {
				body := match[p] + 1
				out = append(out, params(toks, match, p, i, body, match[body])...)
			}
		case t.Kind == Punct && t.Text == "(" && i > 0 && is(match[i]+1, "{") && !blockHeads[toks[i-1].Text] &&
			!is(i-1, "function") && !is(i-2, "function"): // a method or a catch
			body := match[i] + 1
			out = append(out, hidden(toks, i+1, match[i], body, match[body])...)
		case t.Kind == Punct && t.Text == "=>" && i > 0:
			out = append(out, arrow(toks, match, open, i)...)
		}
	}
	return out
}

// Lookup returns the binding name refers to at token index at, or nil: a global, a name the scan did not see
// declared, or one declared in a form that does not tell its value (Declares tells those apart).
func Lookup(bs []Binding, name string, at int) *Binding {
	if b := innermost(bs, name, at); b != nil && b.Kind != opaque {
		return b
	}
	return nil
}

// Declares reports that a declaration of name, in any form, is visible at token index at.
func Declares(bs []Binding, name string, at int) bool { return innermost(bs, name, at) != nil }

// innermost is the latest-starting binding of name whose range holds at.
func innermost(bs []Binding, name string, at int) *Binding {
	var best *Binding
	for k := range bs {
		b := &bs[k]
		if b.Name == name && b.From <= at && at < b.To && (best == nil || b.From >= best.From) {
			best = b
		}
	}
	return best
}

// at reports that toks[i] is the name or punctuator text (never a literal that spells it).
func at(toks []Token, i int, text string) bool {
	return i >= 0 && i < len(toks) && toks[i].Text == text && (toks[i].Kind == Ident || toks[i].Kind == Punct)
}
