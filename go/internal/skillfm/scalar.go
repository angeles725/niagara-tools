package skillfm

import "strings"

// The scalar and flow-collection readers of the frontmatter parser.

// value reads the scalar or flow collection that begins with rest on line i, under a parent indented parent.
func (p *parser) value(i, parent int, rest string) (string, int, []Problem) {
	switch rest[0] {
	case '"', '\'':
		return p.quoted(i, parent, rest)
	case '|', '>':
		return p.block(i, parent, rest)
	case '[', '{':
		return p.flow(i, rest)
	case '@', '`':
		return "", 0, p.fail(i, "a plain scalar cannot start with %q: quote it", rest[:1])
	}
	return p.plain(i, parent, rest)
}

func (p *parser) plain(i, parent int, rest string) (string, int, []Problem) {
	val := stripComment(rest)
	parts := []string{val}
	if colonSpace(val) {
		return "", 0, p.fail(i, "a plain scalar cannot contain \": \" (mapping values are not allowed here): quote it or use a > block")
	}
	j := i + 1
	for ; j < len(p.lines); j++ {
		l := p.lines[j]
		if strings.TrimSpace(l) == "" {
			continue
		}
		if indentOf(l) <= parent || strings.HasPrefix(strings.TrimSpace(l), "#") {
			break
		}
		cont := stripComment(strings.TrimSpace(l))
		if colonSpace(cont) {
			return "", 0, p.fail(j, "a plain scalar cannot contain \": \" (mapping values are not allowed here): quote it or use a > block")
		}
		parts = append(parts, cont)
	}
	return strings.Join(parts, " "), j, nil
}

func colonSpace(s string) bool { return strings.Contains(s, ": ") || strings.HasSuffix(s, ":") }

func stripComment(s string) string {
	if k := strings.Index(s, " #"); k >= 0 {
		s = s[:k]
	}
	return strings.TrimSpace(s)
}

// quoted reads a single- or double-quoted scalar that opens on line i and may continue on indented lines.
func (p *parser) quoted(i, parent int, rest string) (string, int, []Problem) {
	q := rest[0]
	kind := map[byte]string{'"': "double", '\'': "single"}[q]
	var val strings.Builder
	text := rest[1:]
	for j := i; ; {
		if end := closeQuote(text, q); end >= 0 {
			val.WriteString(text[:end])
			if tail := strings.TrimSpace(text[end+1:]); tail != "" && !strings.HasPrefix(tail, "#") {
				return "", 0, p.fail(j, "unexpected text after the closing quote")
			}
			return val.String(), j + 1, nil
		}
		val.WriteString(text + " ")
		j++
		for j < len(p.lines) && strings.TrimSpace(p.lines[j]) == "" {
			j++
		}
		if j >= len(p.lines) {
			return "", 0, p.fail(i, "Missing closing quote: the %s-quoted scalar is never closed", kind)
		}
		if ind := indentOf(p.lines[j]); ind <= parent {
			return "", 0, p.fail(j, "%s-quoted scalar is continued at column %d (an unclosed quote, or a continuation line that is not indented)", kind, ind)
		}
		text = strings.TrimSpace(p.lines[j])
	}
}

// closeQuote is the index in s of the quote that closes a scalar quoted with q (s starts after the opening one), or -1.
func closeQuote(s string, q byte) int {
	for k := 0; k < len(s); k++ {
		switch {
		case q == '"' && s[k] == '\\':
			k++
		case q == '\'' && s[k] == '\'' && k+1 < len(s) && s[k+1] == '\'':
			k++
		case s[k] == q:
			return k
		}
	}
	return -1
}

// block reads a > or | block scalar: the blank or deeper-indented lines that follow its header.
func (p *parser) block(i, parent int, rest string) (string, int, []Problem) {
	if !blockHeader.MatchString(rest) {
		return "", 0, p.fail(i, "invalid block scalar header %q", rest)
	}
	var parts []string
	j := i + 1
	for ; j < len(p.lines); j++ {
		l := p.lines[j]
		if strings.TrimSpace(l) != "" && indentOf(l) <= parent {
			break
		}
		if t := strings.TrimSpace(l); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " "), j, nil
}

// flow reads a [ ] or { } collection that opens on line i and runs until its brackets balance.
func (p *parser) flow(i int, rest string) (string, int, []Problem) {
	depth := 0
	var quote byte
	for j := i; j < len(p.lines); j++ {
		text := rest
		if j > i {
			text = p.lines[j]
		}
		for k := 0; k < len(text); k++ {
			c := text[k]
			switch {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '[' || c == '{':
				depth++
			case c == ']' || c == '}':
				depth--
			}
		}
		if depth <= 0 {
			return rest, j + 1, nil
		}
	}
	return "", 0, p.fail(i, "unterminated flow collection")
}
