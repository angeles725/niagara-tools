package shsrc

import "strings"

// substitution reads the $( ) that starts here.
func (lx *lexer) substitution(line int) {
	lx.pos += 2
	i, inSub := len(lx.subs), lx.inSub
	lx.subs = append(lx.subs, Sub{Line: line}) // its place is the order it opens in
	lx.inSub = true
	toks, closed := lx.commands()
	lx.subs[i].Tokens, lx.inSub = toks, inSub
	if !closed {
		lx.open(line, "$(")
	}
}

// process reads a <( ) or >( ): no substitution of its own, but what it runs belongs to the level around it.
func (lx *lexer) process() {
	line := lx.line
	lx.pos += 2
	toks, closed := lx.commands()
	lx.aside = append(append(lx.aside, Token{Kind: Op, Text: "(", Line: line}), toks...)
	if !closed {
		lx.open(line, "a process substitution")
	}
}

// commands reads code up to the ) that closes it, or to the end of the source, and returns its tokens.
func (lx *lexer) commands() (toks []Token, closed bool) {
	outer, aside, dbl := lx.toks, lx.aside, lx.dbl
	lx.toks, lx.aside, lx.dbl = nil, nil, false
	var cases arms
	for depth := 0; lx.pos < len(lx.src) && !closed; {
		n := len(lx.toks)
		lx.step()
		if len(lx.toks) == n {
			continue
		}
		switch t := lx.toks[n]; {
		case cases.pattern(t):
			lx.toks = lx.toks[:n]
		case t.Kind == Op && t.Text == "(":
			depth++
		case t.Kind == Op && t.Text == ")":
			closed = depth == 0
			depth--
		}
	}
	toks = append(lx.toks, lx.aside...)
	lx.toks, lx.aside, lx.dbl = outer, aside, dbl
	return toks, closed
}

// backticks reads a `...` substitution, or with delim \` one nested in it. Bash ends it at the first delim that no
// backslash escapes, inside a quote too.
func (lx *lexer) backticks(delim string) {
	line := lx.line
	lx.pos += len(delim)
	end := lx.pos
	for end < len(lx.src) && !strings.HasPrefix(lx.src[end:], delim) {
		if lx.src[end] == '\\' {
			end++
		}
		end++
	}
	if end >= len(lx.src) {
		lx.open(line, "a ` substitution")
		lx.pos = len(lx.src)
		return
	}
	src, tick, pending := lx.src, lx.tick, lx.pending
	lx.src, lx.tick, lx.pending = src[:end], true, nil
	i := len(lx.subs)
	lx.subs = append(lx.subs, Sub{Line: line})
	toks, _ := lx.commands()
	lx.subs[i].Tokens = toks
	lx.src, lx.tick, lx.pending = src, tick, pending
	lx.pos = end + len(delim)
}

// arms follows the case statements of a substitution, where the ) that ends a pattern closes nothing.
type arms struct {
	stage  []byte // per open case: 'w' before its "in", 'p' in a pattern, 'b' in an arm's commands
	begun  bool   // the pattern has a token, so a ( is an extglob's and esac is a pattern word
	nested int    // extglob parentheses open in the pattern
	mid    bool   // the next word is not a command word
	last   string
}

// pattern reports whether t is part of a case pattern.
func (a *arms) pattern(t Token) bool {
	atStart, last := !a.mid, a.last
	a.mid, a.last = t.Kind == Word && !Leads(t.Text) && t.Text != "elif", t.Text
	var stage byte
	if len(a.stage) > 0 {
		stage = a.stage[len(a.stage)-1]
	}
	switch {
	case stage == 'p':
		return a.inPattern(t)
	case t.Kind == Word && t.Text == "case" && atStart:
		a.stage = append(a.stage, 'w')
	case stage == 'w' && t.Text == "in", stage == 'b' && (t.Text == ";;" || t.Text == "&" && last == ";"):
		a.stage[len(a.stage)-1], a.begun = 'p', false
	case stage == 'b' && t.Text == "esac" && atStart:
		a.stage = a.stage[:len(a.stage)-1]
	}
	return false
}

// inPattern is pattern while a pattern is being read.
func (a *arms) inPattern(t Token) bool {
	switch {
	case t.Kind == NL || t.Text == "&" && !a.begun: // the & of ;;&
		return false
	case t.Text == "esac" && !a.begun:
		a.stage = a.stage[:len(a.stage)-1]
		return false
	case t.Text == "(" && a.begun:
		a.nested++
	case t.Text == ")" && a.nested > 0:
		a.nested--
	case t.Text == ")":
		a.stage[len(a.stage)-1], a.mid = 'b', false
	}
	a.begun = true
	return true
}
