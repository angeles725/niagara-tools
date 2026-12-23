package servletwriteguard

import (
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// A name stands for one object only while it gets one value: a local assigned once, a parameter never
// assigned, a field the method never assigns. A cursor that moves (x.next()) is assigned too.

// variable is one name of a method: a local or a parameter in the scope of its declaration, or else a field.
type variable struct {
	name     string // with its declaration, so two scopes never share one; "$" opens a method parameter
	from, to int    // the tokens its declaration covers
	sets     int    // the values it gets; a field, and a name declared without "=" or ";", come with one
	value    [2]int // what a local is assigned
	alias    string // the expression it is another name of
	perms    string // the object whose BPermissions it holds
	passed   proven // what a boolean that is true proves
}

// names resolves the names of the method d and counts the values each one gets.
func (a *analysis) names(d javasrc.Decl) {
	open, _ := javasrc.ParamList(a.toks, d.Body[0])
	declared, fields := map[string][]*variable{}, map[string]*variable{}
	declare := func(i, to int, param bool) {
		v := &variable{name: a.toks[i].Text + "@" + strconv.Itoa(i), from: i, to: to}
		if param {
			v.name = "$" + v.name
		}
		if n := a.toks[i+1].Text; n != "=" && n != ";" {
			v.sets = 1
		}
		declared[a.toks[i].Text] = append(declared[a.toks[i].Text], v)
	}
	for i := open + 1; i < d.Body[1]; i++ {
		switch t, next := a.toks[i], a.toks[i+1].Text; {
		case t.Text == "-" && next == ">": // the untyped parameters of a lambda
			to := linescan.StmtEnd(a.toks, i+2)
			if a.toks[i-1].Text != ")" {
				declare(i-1, to, false)
				continue
			}
			for j := i - 2; a.toks[j].Text != "("; j-- {
				if n := a.toks[j+1].Text; n == "," || n == ")" {
					declare(j, to, false)
				}
			}
		case t.Kind == javasrc.TokIdent && strings.Contains("=;,):", next) && a.declares(i):
			to, param := a.scope(i)
			declare(i, to, param)
		}
	}
	for i := open + 1; i < d.Body[1]; i++ {
		name, dot := a.toks[i].Text, a.toks[i-1].Text == "."
		this := dot && a.toks[i-2].Text == "this"
		if a.toks[i].Kind != javasrc.TokIdent || a.toks[i+1].Text == "(" || dot && !this {
			continue
		}
		var v *variable
		for _, c := range declared[name] { // in source order: the last one that covers i is the innermost
			if !this && c.from <= i && i < c.to {
				v = c
			}
		}
		if v == nil {
			if fields[name] == nil {
				fields[name] = &variable{name: name, sets: 1}
			}
			v = fields[name]
		}
		a.refs[i] = v
	}
	for i := open + 1; i < d.Body[1]; i++ {
		switch t, prev, next := a.toks[i].Text, a.toks[i-1], a.toks[i+1].Text; {
		case t == "=" && next != "=" && !strings.Contains("=!<>", prev.Text):
			j := i
			for strings.Contains("+-*/%&|^", a.toks[j-1].Text) {
				j--
			}
			a.moved(chainStart(a.toks, j))
		case (t == "+" || t == "-") && next == t:
			if prev.Kind == javasrc.TokIdent && !notTypes[prev.Text] || prev.Text == "]" {
				a.moved(chainStart(a.toks, i))
			} else {
				a.moved(i + 2)
			}
		case t == "." && cursorMoves[next] && a.toks[i+2].Text == "(":
			a.moved(chainStart(a.toks, i))
		}
	}
}

// moved counts a new value of the name that opens the expression at k.
func (a *analysis) moved(k int) {
	if a.toks[k].Text == "this" && a.toks[k+1].Text == "." {
		k += 2
	}
	if v := a.refs[k]; v != nil {
		v.sets++
	}
}

// scope is the end of what the declaration at i covers, and whether it declares a method parameter.
func (a *analysis) scope(i int) (int, bool) {
	depth := 0
	for j := i - 1; ; j-- {
		switch a.toks[j].Text {
		case ")":
			depth++
		case "(":
			if depth--; depth >= 0 {
				continue
			}
			k := javasrc.CloseOf(a.toks, j) + 1
			local := slices.Contains([]string{"for", "if", "while", "catch", "try"}, a.toks[j-1].Text)
			if a.toks[k].Text == "-" { // a lambda
				k, local = k+2, true
			}
			return linescan.StmtEnd(a.toks, k), !local
		case "{", "}", ";":
			if depth == 0 {
				return a.blockEnd(i), false
			}
		}
	}
}

// cursorMoves are the calls after which a cursor or an iterator answers another object.
var cursorMoves = map[string]bool{"next": true, "nextComponent": true, "nextObject": true, "nextElement": true,
	"previous": true}

var notTypes = map[string]bool{"else": true, "do": true, "return": true, "case": true, "throw": true, "new": true,
	"instanceof": true, "break": true, "continue": true, "assert": true, "yield": true}

// declares reports whether a type stands before the name at i.
func (a *analysis) declares(i int) bool {
	switch t := a.toks[i-1]; t.Text {
	case "]":
		return true
	case ">":
		return a.toks[i-2].Text != "-" // not the arrow of a lambda or a case
	default:
		return t.Kind == javasrc.TokIdent && !notTypes[t.Text]
	}
}

// bind keeps what the value a local is given at the "=" at i stands for.
func (a *analysis) bind(i int) {
	v := a.refs[i-1]
	if v == nil || v.sets != 1 || a.toks[i+1].Text == "=" {
		return
	}
	end := a.exprEnd(i + 1)
	v.value = [2]int{i + 1, end}
	// A call may answer another object each time, so a cast of one is not another name; the user is the user.
	if e := a.object(i+1, end); isUser(e) || !strings.Contains(e, "(") {
		v.alias = e
	}
	if on, _, tail, value := a.source(i+1, end); value && tail == end && chainStart(a.toks, end) <= i+1 {
		v.perms = on
	} else {
		v.passed = a.cond(i+1, end, true)
	}
}
