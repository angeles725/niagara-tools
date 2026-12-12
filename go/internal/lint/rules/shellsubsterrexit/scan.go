package shellsubsterrexit

import "strings"

// subst is one `$(...)` command substitution: the line its `$(` is on and the body as the substitution itself
// runs it. In body, a nested `$(...)` and the text of a double-quoted string are each one placeholder character
// (they are not this substitution's own commands) and comments, heredoc bodies and single-quoted text are blank.
type subst struct {
	line int
	body string
}

// frame kinds of the scan stack.
const (
	kSubst = 'S' // $( ... )
	kParen = 'P' // ( ... ), a subshell, an array or the inner half of $(( ... ))
	kArith = 'A' // the outer half of $(( ... )): its text is arithmetic, in no body
	kDQ    = 'D' // " ... "
)

type frame struct {
	kind byte
	sub  int // index into scanner.subs for kSubst
}

// scanner reads shell source once, left to right, with a small quoting state machine. It is lexical: it does not
// expand anything, does not read ${ } bodies as anything but text and knows no case-pattern parentheses.
type scanner struct {
	src   string
	stack []frame
	subs  []subst
	body  []*strings.Builder // one per subst, parallel to subs
	clean strings.Builder    // the whole file's code: comments, heredoc bodies, quoted text blanked
	line  int
	// heredocs waiting for their body: the delimiter, and whether <<- lets the closing line start with tabs.
	pending []heredoc
}

// scan returns the file's command substitutions in source order and its code view (one line per source line).
func scan(src string) ([]subst, string) {
	s := &scanner{src: src, line: 1}
	s.run()
	for len(s.stack) > 0 { // an unclosed $( ends with the file
		s.pop()
	}
	for i := range s.subs {
		s.subs[i].body = s.body[i].String()
	}
	return s.subs, s.clean.String()
}

func (s *scanner) top() byte {
	if len(s.stack) == 0 {
		return 0
	}
	return s.stack[len(s.stack)-1].kind
}

// nearest is the innermost $( the scan is inside, or -1; the characters of its own level go to its body.
func (s *scanner) nearest() int {
	for k := len(s.stack) - 1; k >= 0; k-- {
		if s.stack[k].kind == kSubst {
			return s.stack[k].sub
		}
		if s.stack[k].kind == kDQ || s.stack[k].kind == kArith {
			return -1 // a quoted string or an arithmetic expansion is one placeholder in the enclosing body
		}
	}
	return -1
}

func (s *scanner) inArith() bool {
	for _, f := range s.stack {
		if f.kind == kArith {
			return true
		}
	}
	return false
}

// emit writes c to the code view and to the body of the substitution whose own level it is on. A blank (a
// comment, a quoted text) keeps its newline so the lines stay aligned.
func (s *scanner) emit(c byte) {
	s.clean.WriteByte(c)
	if k := s.nearest(); k >= 0 && s.top() != kDQ {
		s.body[k].WriteByte(c)
	}
}

func (s *scanner) blank(c byte) {
	if c == '\n' {
		s.emit('\n')
		return
	}
	s.emit(' ')
}

func (s *scanner) pop() {
	s.stack = s.stack[:len(s.stack)-1]
}

func (s *scanner) push(kind byte, sub int) { s.stack = append(s.stack, frame{kind, sub}) }

// placeholder stands for a nested substitution or a quoted string in the body of the substitution around it.
func (s *scanner) placeholder() {
	if k := s.nearest(); k >= 0 {
		s.body[k].WriteByte('q')
	}
}

func (s *scanner) run() {
	src := s.src
	for i := 0; i < len(src); {
		c := src[i]
		if c == '\n' {
			s.line++
			i = s.newline(i)
			continue
		}
		if s.top() == kDQ {
			i = s.inQuote(i)
			continue
		}
		i = s.inCode(i)
	}
}

// inQuote reads one character of a double-quoted string at i.
// openSubst opens the `$(` at i, a placeholder in the body around it.
// inCode reads one character of code (outside any string) at i.
func (s *scanner) inCode(i int) int {
	src := s.src
	c := src[i]
	switch {
	case c == '\\' && i+1 < len(src):
		s.emit(c)
		if src[i+1] == '\n' {
			s.line++
		}
		s.emit(src[i+1])
		return i + 2
	case c == '#' && s.commentStart(i):
		for i < len(src) && src[i] != '\n' {
			s.blank(src[i])
			i++
		}
		return i
	case c == '\'':
		return s.single(i)
	case c == '"':
		s.placeholder()
		s.clean.WriteByte('"')
		s.push(kDQ, 0)
		return i + 1
	case c == '$' && strings.HasPrefix(src[i:], "$(("):
		s.placeholder()
		s.clean.WriteString("$((")
		s.push(kArith, 0)
		s.push(kParen, 0)
		return i + 3
	case c == '$' && strings.HasPrefix(src[i:], "$("):
		return s.openSubst(i)
	case c == '(':
		s.emit(c)
		s.push(kParen, 0)
		return i + 1
	case c == ')':
		switch s.top() {
		case kSubst: // the closing paren belongs to neither body
			s.pop()
			s.clean.WriteByte(c)
		case kParen, kArith:
			s.emit(c)
			s.pop()
		default:
			s.emit(c)
		}
		return i + 1
	case c == '<' && strings.HasPrefix(src[i:], "<<") && !strings.HasPrefix(src[i:], "<<<") && !s.inArith():
		return s.heredocStart(i)
	}
	s.emit(c)
	return i + 1
}

// commentStart: a # begins a comment at the start of a word, never after $ (a $# count) or inside ${#x}.
// single blanks a single-quoted string (or $'...') starting at its opening quote.
