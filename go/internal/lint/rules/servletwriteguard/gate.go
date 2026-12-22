package servletwriteguard

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// Which code a permission decision covers, the code that only runs when its check passed: the branch of an
// `if`, the rest of the block after an `if` that leaves or after a throwing check. There is no call graph: a
// decision and its write are read in the same method body.

// Write is one component write of a file and the permission decisions that stop the request before it.
type Write struct {
	Line   int  // 1-based
	Target bool // a check of the written object
	User   bool // a check of the user's own global permissions
}

// gate is the token range [from, to) that runs only after p passed; rest marks what follows a check in its
// block.
type gate struct {
	from, to int
	p        proven
	rest     bool
}

type analysis struct {
	toks        []javasrc.Token
	al          map[int]aliases
	contextless map[int]bool
	trusted     map[string]bool // gate helpers whose call is a check (helper.go)
	locals      []local
	gates       []gate
}

// Writes are the component writes of f, in source order.
func Writes(f *javasrc.File) []Write {
	code := f.Stripped()
	lines, _ := javasrc.BlankLiterals(code, nil)
	toks := nulls(javasrc.Tokens(code))
	decls := javasrc.Decls(toks)
	a := &analysis{toks: toks, al: aliasesByLine(f.Methods(), lines), contextless: contextless(toks, decls)}
	a.trusted = a.trust(decls)
	for _, d := range decls {
		a.scan(d.Body)
	}
	var out []Write
	for _, w := range writesIn(toks, plainReceivers(lines), requests(toks, decls)) {
		on, invoke := a.object(w.recv[0], w.recv[1]), toks[w.at].Text == "invoke"
		allowed := func(on string) bool {
			return a.passed(w.at, func(p proven) bool { return p[perm{on, false}] || invoke && p[perm{on, true}] })
		}
		out = append(out, Write{Line: toks[w.at].Line + 1, Target: allowed(on), User: allowed(userGlobal)})
	}
	return out
}

// passed reports whether a gate that satisfies ok covers the token at.
func (a *analysis) passed(at int, ok func(proven) bool) bool {
	for _, g := range a.gates {
		if g.from <= at && at < g.to && ok(g.p) {
			return true
		}
	}
	return false
}

// scan reads one method body in order: a local is bound before the conditions that use it.
func (a *analysis) scan(body [2]int) {
	var tries []int
	assigned := map[string]int{}
	for i := body[0]; i < body[1] && i+1 < len(a.toks); i++ {
		if a.toks[i].Text != "=" || a.toks[i+1].Text == "=" || strings.Contains("=!<>", a.toks[i-1].Text) {
			continue
		}
		name := a.toks[i-1]
		if name.Kind == javasrc.TokPunct {
			name = a.toks[i-2] // |=, += …
		}
		assigned[name.Text]++
	}
	for i := body[0]; i < body[1] && i+1 < len(a.toks); i++ {
		switch a.toks[i].Text {
		case "if":
			a.branch(i)
		case "=":
			a.bind(i, assigned)
		case "check", "checkWrite", "checkInvoke":
			a.throwing(i)
		case "try":
			tries = append(tries, i)
		}
	}
	for _, i := range slices.Backward(tries) { // a nested try first, so the outer one sees what it proved
		a.after(i)
	}
}

func (a *analysis) cover(from, to int, p proven, rest bool) {
	a.gates = append(a.gates, gate{from, to, p, rest})
}

// after carries what the block of the try at i proved past it when every catch of the try leaves.
func (a *analysis) after(i int) {
	open := i + 1
	if a.toks[open].Text == "(" {
		open = linescan.CloseParen(a.toks, open) + 1
	}
	shut := a.blockEnd(open + 1)
	end := shut + 1
	for end+1 < len(a.toks) && a.toks[end].Text == "catch" {
		body := linescan.CloseParen(a.toks, end+1) + 1
		if !a.exits(body) {
			return
		}
		end = a.blockEnd(body+1) + 1
	}
	if end+1 < len(a.toks) && a.toks[end].Text == "finally" { // it runs after a refusal too
		end = a.blockEnd(end+2) + 1
	}
	for _, g := range a.gates {
		if g.rest && g.from > open && g.to == shut {
			a.cover(end, a.blockEnd(i), g.p, true)
		}
	}
}

// branch is the gates of the if statement at i: its branch, its else, and the rest of the block when its branch leaves.
func (a *analysis) branch(i int) {
	closing := linescan.CloseParen(a.toks, i+1)
	then := closing + 1
	if then >= len(a.toks) {
		return
	}
	end := a.stmtEnd(then)
	a.cover(then, end, a.cond(i+2, closing, true), false)
	if end < len(a.toks) && a.toks[end].Text == "else" {
		a.cover(end+1, a.stmtEnd(end+1), a.cond(i+2, closing, false), false)
	}
	if (a.startsStatement(i) || a.toks[i-1].Text == ":") && a.exits(then) { // not an `else if`: every path to what follows runs it
		a.cover(end, a.blockEnd(i), a.cond(i+2, closing, false), true)
	}
}

// throwing is the gate of a statement that throws when the user may not: user.check(target, permissions),
// user.checkWrite(target, slot), user.checkInvoke(target, action). It covers the rest of its block.
func (a *analysis) throwing(i int) {
	if a.toks[i-1].Text != "." || a.toks[i+1].Text != "(" {
		return
	}
	closing := linescan.CloseParen(a.toks, i+1)
	args := linescan.ArgRanges(a.toks, i+1)
	start := chainStart(a.toks, i-1)
	if len(args) != 2 || closing+1 >= len(a.toks) || a.toks[closing+1].Text != ";" || start < 1 ||
		!a.startsStatement(start) || !isUser(a.object(start, i-1)) {
		return
	}
	a.cover(closing+2, a.blockEnd(i), a.allow(a.object(args[0][0], args[0][1]), i, closing), true)
}

// declares reports whether a type stands before the name at i.
func (a *analysis) declares(i int) bool {
	switch t := a.toks[i-1]; t.Text {
	case "else", "do", "return":
		return false
	case "]":
		return true
	case ">":
		return a.toks[i-2].Text != "-" // not the arrow of a lambda or a case
	default:
		return t.Kind == javasrc.TokIdent
	}
}
