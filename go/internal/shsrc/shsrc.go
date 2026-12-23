// Package shsrc reads Bash source for the lint rules: the words, operators and newlines of a script, its command
// substitutions and its code view (the source with comments, quoted text and heredoc bodies blanked).
//
// A word keeps its quotes and expansions: '...', "...", $'...' (all may span lines), $(...), `...`, ${...}, $((...)),
// <(...), >(...) and redirections, a heredoc operator with its delimiter. (( )) is one word, and inside [[ ]] the
// operators are words. What a substitution runs is read as code, so a comment, a heredoc, a quote or the ) of a
// case pattern inside it does not end it. A quote, expansion, substitution or heredoc still open at the end of the
// file is an error.
//
// Not read: the body of a heredoc, although bash expands $( ) in an unquoted one; the expression of $(( )) and (( ))
// beyond its quotes and substitutions; a second level of escaped backticks; aliases; and any text that only runs
// later (eval, bash -c, a trap string). It does not stop at exit: data after it is read as code.
package shsrc

import (
	"fmt"
	"strings"
)

// Kind is what a token is.
type Kind int

// The token kinds: a word, a control operator (&& || ;; ; & | |& ( )) and a newline.
const (
	Word Kind = iota
	Op
	NL
)

// Token is one word, operator or newline and its 1-based line.
type Token struct {
	Kind Kind
	Text string
	Line int
}

// Sub is one command substitution, $( ) or backticks: the line it opens on and the tokens it runs itself, case
// patterns left out. A nested substitution is a Sub of its own and part of a word here; the tokens of a <( ) or >( )
// inside it follow, each group after a "(".
type Sub struct {
	Line   int
	Tokens []Token
}

// Script is a script as read: the tokens of its own level, its substitutions in the order they open and its code view,
// which has the lines of the source.
type Script struct {
	Tokens []Token
	Subs   []Sub
	Code   string
}

// Leads reports whether the word after w is still a command word.
func Leads(w string) bool {
	switch w {
	case "!", "{", "time", "then", "do", "else", "if", "while", "until":
		return true
	}
	return false
}

type lexer struct {
	src     string
	pos     int
	line    int
	toks    []Token
	aside   []Token // what the <( ) and >( ) of the current level run
	subs    []Sub
	code    []byte // src with comments, quoted text and heredoc bodies blanked
	pending []heredoc
	dbl     bool // inside [[ ]]
	inSub   bool // inside $( )
	tick    bool // inside backticks, where \` opens a nested substitution
	err     error
}

// Read reads src. The error names the first construct left open; what was read is returned with it.
func Read(src string) (Script, error) {
	lx := &lexer{src: src, line: 1, code: []byte(src)}
	for lx.pos < len(lx.src) {
		lx.step()
	}
	return Script{Tokens: lx.toks, Subs: lx.subs, Code: string(lx.code)}, lx.err
}

func (lx *lexer) open(line int, what string) {
	if lx.err == nil {
		lx.err = fmt.Errorf("line %d: %s is not closed", line, what)
	}
}

func (lx *lexer) emit(k Kind, line, start int) {
	lx.toks = append(lx.toks, Token{Kind: k, Text: lx.src[start:lx.pos], Line: line})
}

func (lx *lexer) peek(off int) byte {
	if lx.pos+off < len(lx.src) {
		return lx.src[lx.pos+off]
	}
	return 0
}

// pass moves over one byte that means nothing to the reader.
func (lx *lexer) pass() {
	if lx.src[lx.pos] == '\n' {
		lx.line++
	}
	lx.pos++
}

// blank is pass for a byte that is not code.
func (lx *lexer) blank() {
	if lx.src[lx.pos] != '\n' {
		lx.code[lx.pos] = ' '
	}
	lx.pass()
}

// step reads the next blank, comment, newline, operator or word.
func (lx *lexer) step() {
	start, line := lx.pos, lx.line
	switch c := lx.src[lx.pos]; {
	case c == ' ' || c == '\t' || c == '\r':
		lx.pos++
	case c == '\\' && lx.peek(1) == '\n':
		lx.escape()
	case c == '#':
		for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' {
			lx.blank()
		}
	case c == '\n':
		lx.pos++
		lx.emit(NL, line, start)
		lx.line++
		lx.heredocs()
	case c == '(' && lx.peek(1) == '(' && !lx.dbl:
		lx.pos += 2
		lx.balanced('(', ')', 2, false)
		lx.emit(Word, line, start)
	case lx.operator() > 0:
		lx.pos += lx.operator()
		lx.emit(Op, line, start)
	default:
		lx.word()
	}
}

// operator is the length of the control operator here, 0 when none starts here (&> is a redirection).
func (lx *lexer) operator() int {
	c, next := lx.src[lx.pos], lx.peek(1)
	switch {
	case lx.dbl || c == '&' && next == '>' || !strings.ContainsRune(";&|()", rune(c)):
		return 0
	case c == next && c != '(' && c != ')', c == '|' && next == '&':
		return 2
	}
	return 1
}
