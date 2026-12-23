package shsrc

import "strings"

// heredoc is a here-document waiting for its body: its delimiter, whether <<- lets the closing line start with tabs,
// and the line of its operator.
type heredoc struct {
	delim string
	tabs  bool
	line  int
}

// heredoc reads `<<[-] DELIM`, the delimiter bare or quoted, and queues the body.
func (lx *lexer) heredoc() {
	h := heredoc{line: lx.line}
	lx.pos += 2
	if lx.peek(0) == '-' {
		h.tabs = true
		lx.pos++
	}
	for lx.peek(0) == ' ' || lx.peek(0) == '\t' {
		lx.pos++
	}
	start := lx.pos
	if q := lx.peek(0); q == '\'' || q == '"' {
		if end := strings.IndexByte(lx.src[lx.pos+1:], q); end >= 0 {
			lx.pos += end + 2
		}
	}
	for lx.pos < len(lx.src) && !strings.ContainsRune(" \t\r\n;|&<>()`", rune(lx.src[lx.pos])) {
		lx.pos++
	}
	h.delim = strings.NewReplacer("'", "", "\"", "", "\\", "").Replace(lx.src[start:lx.pos])
	if h.delim != "" {
		lx.pending = append(lx.pending, h)
	}
}

// heredocs skips and blanks the bodies that start here, one after the other.
func (lx *lexer) heredocs() {
	for _, h := range lx.pending {
		if !lx.body(h) {
			lx.open(h.line, "the heredoc <<"+h.delim)
		}
	}
	lx.pending = nil
}

// body skips the lines of h up to and including its delimiter line, and reports whether there is one. Inside $( ) bash
// also ends the body at `DELIM)`, whose ) is left to close the substitution.
func (lx *lexer) body(h heredoc) bool {
	for lx.pos < len(lx.src) {
		text, _, more := strings.Cut(lx.src[lx.pos:], "\n")
		t := strings.TrimRight(text, "\r")
		if h.tabs {
			t = strings.TrimLeft(t, "\t")
		}
		n := len(text)
		if lx.inSub && strings.HasPrefix(t, h.delim+")") {
			n, t, more = strings.Index(text, h.delim+")")+len(h.delim), h.delim, false
		}
		for ; n > 0; n-- {
			lx.blank()
		}
		if more {
			lx.pass()
		}
		if t == h.delim {
			return true
		}
	}
	return false
}
