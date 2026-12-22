// The DTD tokens expat reads outside the root element (see prolog.go).

package pyxml

import (
	"strings"
)

const (
	tokOther = iota
	tokPERef
)

// prologToken scans one DTD token at i (not white space, not '<'): an invalid or cut token is
// returned as the error, a valid one as its end and kind.
func (p *xparser) prologToken(i int) (int, int, error) {
	c := p.r[i]
	switch {
	case c == bad || !isXMLChar(c):
		return i, 0, p.fail(i, errInvalid)
	case isNameChar(c):
		return p.prologName(i)
	case c == '"' || c == '\'':
		e := i + 1
		for ; !p.eof(e) && p.r[e] != c; e++ {
			if d := p.r[e]; d == bad || !isXMLChar(d) {
				return i, 0, p.fail(e, errInvalid)
			}
		}
		if p.eof(e) {
			return i, 0, p.fail(i, errUnclosed)
		}
		return p.afterName(e+1, ">%[", false)
	case c == '#' || c == '%':
		if p.eof(i + 1) {
			return i, 0, p.fail(i, errUnclosed)
		}
		if c == '%' && isS(p.r[i+1]) {
			return i + 1, tokOther, nil
		}
		if !qStart(p.r[i+1]) {
			return i, 0, p.fail(i+1, errInvalid)
		}
		e := p.scanNC(i + 1)
		if c == '#' {
			return p.afterName(e, ")|>%,", false)
		}
		if p.eof(e) {
			return i, 0, p.fail(i, errUnclosed)
		}
		if p.r[e] != ';' {
			return i, 0, p.fail(e, errInvalid)
		}
		return e + 1, tokPERef, nil
	case c == ')':
		return p.afterName(i+1, ">,|)", true)
	case strings.ContainsRune("[]>(|,", c):
		return i + 1, tokOther, nil
	}
	return i, 0, p.fail(i, errInvalid)
}

// prologName scans a name token at i. Under namespace processing a ':' makes a name prefixed;
// a ':' at the start, a second one or one not followed by a name character makes it an NMTOKEN,
// which cannot take an occurrence indicator; a name cut right after its ':' is unclosed.
func (p *xparser) prologName(i int) (int, int, error) {
	nmtoken, prefixed := !qStart(p.r[i]), false
	e := i + 1
	for ; e < p.n && isNameChar(p.r[e]); e++ {
		switch {
		case p.r[e] != ':' || nmtoken:
		case prefixed:
			nmtoken = true
		case p.eof(e + 1):
			return i, 0, p.fail(i, errUnclosed)
		case p.r[e+1] != ':' && isNameChar(p.r[e+1]):
			prefixed = true
		default:
			nmtoken = true
		}
	}
	return p.afterName(e, ">)[%,|", !nmtoken)
}

// afterName checks the character ending a name-like token at e: white space, the end of
// input, one of ends, or (with occurrence) one of "*?+".
func (p *xparser) afterName(e int, ends string, occurrence bool) (int, int, error) {
	if p.eof(e) {
		return e, tokOther, nil
	}
	c := p.r[e]
	switch {
	case isS(c) || strings.ContainsRune(ends, c):
		return e, tokOther, nil
	case occurrence && strings.ContainsRune("*?+", c):
		return e + 1, tokOther, nil
	}
	return e, 0, p.fail(e, errInvalid)
}
