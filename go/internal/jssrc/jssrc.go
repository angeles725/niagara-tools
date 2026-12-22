// Package jssrc is a minimal, literal-aware JavaScript tokenizer for the lint rules: comments are dropped,
// and "..." / '...' strings, `...` template literals (${...} nesting followed) and /.../ regex literals are
// single tokens, so a // or a quote inside one is never read as code. It is not a parser: a / is a regex
// when the token before it cannot end an expression (an operator, an opening bracket, a keyword such as
// return, the head of an if or a loop, a block, or the start of input), else a division (see regex.go).
// Scanning is byte-wise; non-ASCII bytes are identifier characters.
package jssrc

import "strings"

// Kind is a token class.
type Kind int

// The token kinds.
const (
	Ident    Kind = iota // a name or a keyword
	Number               // a numeric literal
	String               // "..." or '...'; Text is the source between the quotes, escapes as written
	Template             // `...`; Text is the source between the backticks, ${...} included
	Regex                // /.../flags; Text is the whole literal
	Punct                // an operator or punctuator
)

func (k Kind) String() string {
	return [...]string{"ident", "number", "string", "template", "regex", "punct"}[k]
}

// Token is one token; Line is the 0-based line it starts on. A Template's Subs are the tokens of each of its
// ${...} substitutions, in order (nested templates carry their own).
type Token struct {
	Kind Kind
	Line int
	Text string
	Subs [][]Token
}

// operators are the multi-byte punctuators, longest first; every other punctuator is one byte.
var operators = []string{">>>=", "...", "===", "!==", "**=", "<<=", ">>=", ">>>", "&&=", "||=", "??=",
	"==", "!=", "=>", "<=", ">=", "&&", "||", "??", "?.", "++", "--", "+=", "-=", "*=", "/=", "%=", "&=",
	"|=", "^=", "**", "<<", ">>"}

type scanner struct {
	src  string
	i    int
	line int
	out  []Token
	// closedRegex: what the last ")" or "}" closed is followed by a regex (see regex.go)
	closedRegex bool
	spans       []Span // the comment and literal-content byte spans, in the order they close
}

// Tokens tokenizes lines (as javasrc.Lines splits them; a trailing "\r" is whitespace).
func Tokens(lines []string) []Token {
	s := &scanner{src: strings.Join(lines, "\n")}
	s.run(false)
	return s.out
}

// Code is lines with every comment and the contents of every string, template and regex literal replaced by
// blanks (quotes, backticks and slashes kept, line breaks kept), so each line keeps its length and a pattern
// matched on it sees code only: a "//" in a string, a call quoted in a template or a brace in a regex is gone.
func Code(lines []string) []string {
	s := &scanner{src: strings.Join(lines, "\n")}
	s.run(false)
	b := []byte(s.src)
	for _, sp := range s.spans {
		for k := sp.From; k < sp.To && k < len(b); k++ {
			if b[k] != '\n' {
				b[k] = ' '
			}
		}
	}
	return strings.Split(string(b), "\n")
}

// run scans tokens until the input ends or, inside a template substitution (sub), its closing }.
func (s *scanner) run(sub bool) {
	depth, b := 0, brackets{first: len(s.out)}
	for s.i < len(s.src) {
		c := s.src[s.i]
		start, line := s.i, s.line
		switch {
		case c == '\n':
			s.line++
			s.i++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			s.i++
		case strings.HasPrefix(s.src[s.i:], "//"):
			for s.i < len(s.src) && s.src[s.i] != '\n' {
				s.i++
			}
			s.mark(Comment, start, s.i)
		case strings.HasPrefix(s.src[s.i:], "/*"):
			end := strings.Index(s.src[s.i+2:], "*/")
			if end < 0 {
				end = len(s.src) - s.i - 4
			}
			s.skip(s.i + 2 + end + 2)
			s.mark(Comment, start, s.i)
		case c == '"' || c == '\'':
			end := s.str(c)
			s.mark(Literal, start+1, end)
			s.emit(String, line, s.src[start+1:end])
		case c == '`':
			s.i++
			end, subs := s.template()
			s.mark(Literal, start+1, end)
			s.out = append(s.out, Token{Template, line, s.src[start+1 : end], subs})
		case c == '/' && s.regexOK(b.first):
			s.regex()
			text := s.src[start:s.i]
			s.mark(Literal, start+1, start+max(strings.LastIndexByte(text, '/'), 1))
			s.emit(Regex, line, text)
		case ident(c):
			s.word("")
			s.emit(Ident, line, s.src[start:s.i])
		case digit(c):
			s.word(".")
			s.emit(Number, line, s.src[start:s.i])
		default:
			if sub && c == '}' && depth == 0 {
				s.i++
				return
			}
			if c == '{' {
				depth++
			} else if c == '}' {
				depth--
			}
			s.punct(&b)
		}
	}
}

// punct reads one operator or punctuator, the longest that matches.
func (s *scanner) punct(b *brackets) {
	op := string(s.src[s.i])
	for _, o := range operators {
		if strings.HasPrefix(s.src[s.i:], o) {
			op = o
			break
		}
	}
	s.track(b, op)
	s.i += len(op)
	s.emit(Punct, s.line, op)
}

// word reads a run of name characters and digits, plus the bytes of extra.
func (s *scanner) word(extra string) {
	for s.i < len(s.src) && (ident(s.src[s.i]) || digit(s.src[s.i]) || strings.IndexByte(extra, s.src[s.i]) >= 0) {
		s.i++
	}
}

func (s *scanner) emit(k Kind, line int, text string) {
	s.out = append(s.out, Token{Kind: k, Line: line, Text: text})
}

func ident(c byte) bool { return c == '_' || c == '$' || c >= 0x80 || ('a' <= c|0x20 && c|0x20 <= 'z') }
func digit(c byte) bool { return '0' <= c && c <= '9' }
