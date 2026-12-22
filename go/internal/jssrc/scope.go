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
	pattern := func(i int) bool { return is(i, "{") || is(i, "[") }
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
			last := i + 1 // the last token of the first declared name or pattern
			if pattern(last) {
				last = match[last]
			}
			if is(i-2, "for") && is(i-1, "(") && is(last+1, "of") {
				end := match[i-1]
				body := min(end+1, len(toks))
				to := Expr(toks, body)
				if is(body, "{") {
					to = match[body]
				}
				if pattern(i + 1) {
					out = append(out, hidden(toks, i+1, last, body, to)...)
				} else {
					out = append(out, Binding{Name: toks[i+1].Text, Kind: Of, Const: t.Text == "const", At: i + 1,
						From: body, To: to, Init: [2]int{i + 3, end}})
				}
				continue
			}
			for j := i + 1; j < len(toks) && (toks[j].Kind == Ident || pattern(j)); {
				b := Binding{Name: toks[j].Text, Kind: Decl, Const: t.Text == "const", At: j, From: j, To: blockEnd()}
				next := j + 1
				if pattern(j) {
					next = match[j] + 1
				}
				if is(next, "=") {
					b.Init = [2]int{next + 1, Expr(toks, next+1)}
					next = b.Init[1]
				}
				if pattern(j) {
					out = append(out, hidden(toks, j, match[j], j, b.To)...)
				} else {
					out = append(out, b)
				}
				if !is(next, ",") {
					break
				}
				j = next + 1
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
			start, body := i-1, i+1
			to := Expr(toks, body)
			if is(body, "{") {
				to = match[body]
			}
			if toks[i-1].Kind == Ident {
				out = append(out, Binding{Name: toks[i-1].Text, Kind: Param, At: i - 1, From: body, To: to, Fn: i - 1})
			} else if is(i-1, ")") {
				start = open[i-1]
				out = append(out, params(toks, match, start, start, body, to)...)
			}
		}
	}
	return out
}

// blockHeads are the words whose (...) before a { declares no parameter.
var blockHeads = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "with": true, "await": true}

// hidden is the opaque bindings, visible in [from, to), of the names a pattern or parameter list toks[a:b]
// declares: every name that is no property key, member or default value.
func hidden(toks []Token, a, b, from, to int) []Binding {
	var out []Binding
	for j := a; j < b && j < len(toks); j++ {
		if at(toks, j, "=") { // a default value declares nothing
			j = Expr(toks, j+1) - 1
		} else if toks[j].Kind == Ident && !at(toks, j+1, ":") && !at(toks, j-1, ".") {
			out = append(out, Binding{Name: toks[j].Text, Kind: opaque, At: j, From: from, To: to})
		}
	}
	return out
}

// params is the bindings of the parameter list opened at toks[lp], visible in [from, to); fn is the token the
// function starts with. A default value is skipped; a destructured or rest parameter only hides.
func params(toks []Token, match []int, lp, fn, from, to int) []Binding {
	var out []Binding
	idx := 0
	for j := lp + 1; j < match[lp] && j < len(toks); idx++ {
		end := Expr(toks, j)
		if toks[j].Kind == Ident {
			out = append(out, Binding{Name: toks[j].Text, Kind: Param, At: j, From: from, To: to, Fn: fn, Index: idx})
		} else {
			out = append(out, hidden(toks, j, end, from, to)...)
		}
		j = end
		if j >= match[lp] || !at(toks, j, ",") {
			break
		}
		j++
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
