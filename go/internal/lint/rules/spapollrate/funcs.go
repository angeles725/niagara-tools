package spapollrate

import "github.com/angeles725/niagara-tools/go/internal/jssrc"

// fn is a named function and its body range [from, to) in tokens.
type fn struct {
	name     string
	from, to int
}

// notMethod are the keywords that take a parenthesized header and a block: `if (x) {` is no method shorthand.
var notMethod = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "catch": true, "function": true, "with": true, "return": true}

// functions finds the named functions: `function name(`, `name = function(` / `name = (...) =>` / `name: ...` (also
// async), and the method shorthand `name(...) {`.
func functions(toks []jssrc.Token, match []int) []fn {
	var out []fn
	add := func(name string, from, to int) {
		if name != "" && from < len(toks) && to <= len(toks) {
			out = append(out, fn{name, from, to})
		}
	}
	for i, t := range toks {
		switch {
		case t.Text == "function" && t.Kind == jssrc.Ident:
			k, name := i+1, ""
			if k < len(toks) && toks[k].Kind == jssrc.Ident {
				name, k = toks[k].Text, k+1
			} else {
				name = bound(toks, i)
			}
			if k < len(toks) && toks[k].Text == "(" && match[k]+1 < len(toks) && toks[match[k]+1].Text == "{" {
				add(name, match[k]+1, match[match[k]+1])
			}
		case t.Text == "=>":
			from, to := i+1, 0
			if from < len(toks) && toks[from].Text == "{" {
				to = match[from]
			} else {
				to = jssrc.Expr(toks, from)
			}
			add(bound(toks, arrowStart(toks, match, i)), from, to)
		case t.Kind == jssrc.Ident && !notMethod[t.Text] && i+1 < len(toks) && toks[i+1].Text == "(" && match[i+1]+1 < len(toks) &&
			toks[match[i+1]+1].Text == "{" && (i == 0 || (toks[i-1].Text != "." && toks[i-1].Text != "new")):
			add(t.Text, match[i+1]+1, match[match[i+1]+1])
		}
	}
	return out
}

// arrowStart is the token where the arrow function whose "=>" is toks[i] begins: its parameter list or its one
// parameter.
func arrowStart(toks []jssrc.Token, match []int, i int) int {
	if i == 0 {
		return 0
	}
	if toks[i-1].Text == ")" {
		for k := i - 1; k >= 0; k-- {
			if match[k] == i-1 {
				return k
			}
		}
	}
	return i - 1
}

// bound is the name `name =` or `name :` right before the function that starts at toks[i] (an `async` before it is
// skipped), "" when there is none.
func bound(toks []jssrc.Token, i int) string {
	k := i - 1
	if k >= 0 && toks[k].Text == "async" {
		k--
	}
	if k >= 1 && (toks[k].Text == "=" || toks[k].Text == ":") && toks[k-1].Kind == jssrc.Ident {
		return toks[k-1].Text
	}
	return ""
}

// rearms reports whether the setTimeout at toks[i] with first argument arg re-arms the function it stands in: that
// function's name is the callback, or appears in an inline callback.
func rearms(toks []jssrc.Token, fns []fn, i int, arg [2]int) bool {
	for _, f := range fns {
		if i < f.from || i >= f.to {
			continue
		}
		for k := arg[0]; k < arg[1]; k++ {
			if toks[k].Kind == jssrc.Ident && toks[k].Text == f.name {
				return true
			}
		}
	}
	return false
}
