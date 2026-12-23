package shsrc

import "strings"

// word reads one shell word, quotes, expansions and redirection operators included.
func (lx *lexer) word() {
	start, line := lx.pos, lx.line
	for lx.pos < len(lx.src) && !lx.ends(start) {
		lx.piece()
	}
	lx.emit(Word, line, start)
	switch lx.src[start:lx.pos] {
	case "[[":
		lx.dbl = true
	case "]]":
		lx.dbl = false
	}
}

// ends reports whether the word that began at start ends here.
func (lx *lexer) ends(start int) bool {
	switch c := lx.src[lx.pos]; {
	case c == ' ' || c == '\t' || c == '\n' || c == '\r':
		return true
	case c == '\\':
		return lx.peek(1) == '\n'
	case lx.dbl && lx.src[start:lx.pos] != "]]":
		return false
	case c == '&': // 2>&1, >& and &> are redirections; a bare & ends the word
		if lx.pos == start {
			return lx.peek(1) != '>'
		}
		return lx.src[lx.pos-1] != '>' && lx.src[lx.pos-1] != '<'
	default:
		return strings.IndexByte(";|()", c) >= 0
	}
}

// piece reads one byte of a word, or the quoted text, expansion or heredoc operator that begins there.
func (lx *lexer) piece() {
	switch c := lx.src[lx.pos]; {
	case c == '\\':
		lx.escape()
	case c == '\'':
		lx.literal(false)
	case c == '"':
		lx.double()
	case c == '`':
		lx.backticks("`")
	case c == '$':
		lx.dollar(false)
	case (c == '<' || c == '>') && lx.peek(1) == '(':
		lx.process()
	case c == '<' && lx.peek(1) == '<' && lx.peek(2) == '<': // a here-string
		lx.pos += 3
	case c == '<' && lx.peek(1) == '<':
		lx.heredoc()
	default:
		lx.pos++
	}
}

// escape reads a backslash and the byte it escapes.
func (lx *lexer) escape() {
	if lx.tick && lx.peek(1) == '`' {
		lx.backticks("\\`")
		return
	}
	lx.pos++
	if lx.pos < len(lx.src) {
		lx.pass()
	}
}

// dollar reads what a $ begins; quoted says it stands inside "...".
func (lx *lexer) dollar(quoted bool) {
	line := lx.line
	switch next := lx.peek(1); {
	case next == '(' && lx.peek(2) == '(':
		lx.pos += 3
		lx.balanced('(', ')', 2, false)
	case next == '(':
		lx.substitution(line)
	case next == '{':
		lx.pos += 2
		lx.balanced(0, '}', 1, quoted)
	case next == '\'' && !quoted:
		lx.pos++
		lx.literal(true)
	default:
		lx.pos++
	}
}

// literal reads '...', or with escapes $'...' from its quote, and blanks the text.
func (lx *lexer) literal(escapes bool) {
	line := lx.line
	for lx.pos++; lx.pos < len(lx.src); lx.blank() {
		switch {
		case lx.src[lx.pos] == '\'':
			lx.pos++
			return
		case escapes && lx.src[lx.pos] == '\\' && lx.pos+1 < len(lx.src):
			lx.blank()
		}
	}
	lx.open(line, "a ' string")
}

// double reads "...", blanking the text around its expansions.
func (lx *lexer) double() {
	line := lx.line
	for lx.pos++; lx.pos < len(lx.src); {
		switch lx.src[lx.pos] {
		case '"':
			lx.pos++
			return
		case '\\':
			lx.blank()
			if lx.pos < len(lx.src) {
				lx.blank()
			}
		case '$':
			lx.dollar(true)
		case '`':
			lx.backticks("`")
		default:
			lx.blank()
		}
	}
	lx.open(line, `a " string`)
}

// balanced reads to the close that brings depth to 0: the rest of (( )), or of ${ } where open is 0 because a bare {
// does not nest. quoted says the ${ } stands inside "...", where a ' is text.
func (lx *lexer) balanced(open, close byte, depth int, quoted bool) {
	line := lx.line
	for lx.pos < len(lx.src) {
		switch c := lx.src[lx.pos]; {
		case c == '\\':
			lx.escape()
		case c == '\'' && !quoted:
			lx.literal(false)
		case c == '"':
			lx.double()
		case c == '$':
			lx.dollar(quoted)
		case c == '`':
			lx.backticks("`")
		default:
			lx.pass()
			if c == open {
				depth++
			}
			if c == close {
				if depth--; depth == 0 {
					return
				}
			}
		}
	}
	if close == '}' {
		lx.open(line, "${")
		return
	}
	lx.open(line, "((")
}
