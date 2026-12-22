package jssrc

// pattern reports that toks[i] opens a destructuring pattern.
func pattern(toks []Token, i int) bool { return at(toks, i, "{") || at(toks, i, "[") }

// forOf is the bindings of a for (const|let|var <name> of <expr>) whose keyword is toks[i]; ok false when it is
// no such loop.
func forOf(toks []Token, match []int, i int) ([]Binding, bool) {
	last := i + 1 // the last token of the first declared name or pattern
	if pattern(toks, last) {
		last = match[last]
	}
	if !at(toks, i-2, "for") || !at(toks, i-1, "(") || !at(toks, last+1, "of") {
		return nil, false
	}
	end := match[i-1]
	body := min(end+1, len(toks))
	to := Expr(toks, body)
	if at(toks, body, "{") {
		to = match[body]
	}
	if pattern(toks, i+1) {
		return hidden(toks, i+1, last, body, to), true
	}
	return []Binding{{Name: toks[i+1].Text, Kind: Of, Const: toks[i].Text == "const", At: i + 1,
		From: body, To: to, Init: [2]int{i + 3, end}}}, true
}

// declarators is the bindings of the const, let or var declaration at toks[i], visible up to to.
func declarators(toks []Token, match []int, i, to int) []Binding {
	var out []Binding
	for j := i + 1; j < len(toks) && (toks[j].Kind == Ident || pattern(toks, j)); {
		b := Binding{Name: toks[j].Text, Kind: Decl, Const: toks[i].Text == "const", At: j, From: j, To: to}
		next := j + 1
		if pattern(toks, j) {
			next = match[j] + 1
		}
		if at(toks, next, "=") {
			b.Init = [2]int{next + 1, Expr(toks, next+1)}
			next = b.Init[1]
		}
		if pattern(toks, j) {
			out = append(out, hidden(toks, j, match[j], j, b.To)...)
		} else {
			out = append(out, b)
		}
		if !at(toks, next, ",") {
			break
		}
		j = next + 1
	}
	return out
}

// arrow is the parameter bindings of the arrow function whose "=>" is toks[i]; open holds the opener of each
// closing bracket.
func arrow(toks []Token, match, open []int, i int) []Binding {
	body := i + 1
	to := Expr(toks, body)
	if at(toks, body, "{") {
		to = match[body]
	}
	if toks[i-1].Kind == Ident {
		return []Binding{{Name: toks[i-1].Text, Kind: Param, At: i - 1, From: body, To: to, Fn: i - 1}}
	}
	if at(toks, i-1, ")") {
		start := open[i-1]
		return params(toks, match, start, start, body, to)
	}
	return nil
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
