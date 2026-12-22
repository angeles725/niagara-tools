// Start tags, end tags and namespaces of the expat-compatible parser (see pyxml.go).

package pyxml

// startTag parses "<name attr='v'...>" or "/>" from its '<'.
func (p *xparser) startTag(s int) (int, error) {
	if !qStart(p.at(s + 1)) { // the prolog hands over any non-ASCII character after '<'
		return s, p.fail(s+1, errInvalid)
	}
	i, err := p.scanQName(s + 1)
	if err != nil {
		return s, err
	}
	qname := string(p.r[s+1 : i])
	var raws []rawAttr
	empty := false
	for done := false; !done; {
		sawS := false
		for !p.eof(i) && isS(p.r[i]) {
			i, sawS = i+1, true
		}
		if p.eof(i) {
			return s, p.fail(s, errUnclosed)
		}
		switch c := p.r[i]; {
		case c == '>':
			i, done = i+1, true
		case c == '/':
			if p.eof(i + 1) {
				return s, p.fail(s, errUnclosed)
			}
			if p.r[i+1] != '>' {
				return s, p.fail(i+1, errInvalid)
			}
			i, done, empty = i+2, true, true
		case sawS && qStart(c):
			a, next, err := p.attribute(s, i)
			if err != nil {
				return s, err
			}
			raws, i = append(raws, a), next
		default:
			return s, p.fail(i, errInvalid)
		}
	}
	return i, p.openElement(s, qname, raws, empty)
}

// attribute scans name S? = S? quoted-value starting at the name.
func (p *xparser) attribute(s, i int) (rawAttr, int, error) {
	a := rawAttr{pos: i}
	i, err := p.scanQName(i)
	if err != nil {
		return a, i, err
	}
	a.name = string(p.r[a.pos:i])
	for !p.eof(i) && isS(p.r[i]) {
		i++
	}
	if p.eof(i) {
		return a, i, p.fail(s, errUnclosed)
	}
	if p.r[i] != '=' {
		return a, i, p.fail(i, errInvalid)
	}
	for i++; !p.eof(i) && isS(p.r[i]); i++ {
	}
	if p.eof(i) {
		return a, i, p.fail(s, errUnclosed)
	}
	q := p.r[i]
	if q != '"' && q != '\'' {
		return a, i, p.fail(i, errInvalid)
	}
	a.vs = i + 1
	for i = a.vs; ; {
		if p.eof(i) {
			return a, i, p.fail(s, errUnclosed)
		}
		switch c := p.r[i]; {
		case c == q:
			a.ve = i
			return a, i + 1, nil
		case c == '<' || c == bad || !isXMLChar(c):
			return a, i, p.fail(i, errInvalid)
		case c == '&':
			e, err := p.refSyntax(i, s)
			if err != nil {
				return a, i, err
			}
			i = e
		default:
			i++
		}
	}
}

// endTag parses "</name S?>" from its '<' and closes the open element.
func (p *xparser) endTag(s int) (int, error) {
	i := s + 2
	if p.eof(i) {
		return s, p.fail(s, errUnclosed)
	}
	if !qStart(p.r[i]) {
		return s, p.fail(i, errInvalid)
	}
	e := p.scanName(i) // expat's end-tag scanner takes any colons
	j := e
	for !p.eof(j) && isS(p.r[j]) {
		j++
	}
	if p.eof(j) {
		return s, p.fail(s, errUnclosed)
	}
	if p.r[j] != '>' {
		return s, p.fail(j, errInvalid)
	}
	if top := p.stack[len(p.stack)-1]; string(p.r[i:e]) != top.qname {
		return s, p.fail(i, errMismatch)
	}
	p.stack = p.stack[:len(p.stack)-1]
	return j + 1, nil
}
