package pyjson

import (
	"unicode/utf8"
)

func hexVal(s []byte) (rune, bool) {
	if len(s) < 4 {
		return 0, false
	}
	var r rune
	for _, c := range s[:4] {
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			r = r<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			r = r<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	return r, true
}

var unescape = map[byte]byte{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}

// str decodes a string (strict: a raw control character is an error). A high surrogate escape
// followed by a low one joins into one code point; any other surrogate stays lone (WTF-8).
func (d *decoder) str() (any, error) {
	start := d.i
	unterminated := &SyntaxError{Offset: start, Msg: "Unterminated string starting at"}
	d.i++
	var b []byte
	for {
		if d.i >= len(d.s) {
			return nil, unterminated
		}
		c := d.s[d.i]
		switch {
		case c == '"':
			d.i++
			return string(b), nil
		case c == '\\':
			if d.i+1 >= len(d.s) { // a backslash ends the input
				return nil, unterminated
			}
			r, err := d.escape()
			if err != nil {
				return nil, err
			}
			b = appendWTF8(b, r)
		case c < 0x20:
			return nil, d.fail("Invalid control character at")
		case c < utf8.RuneSelf:
			b = append(b, c)
			d.i++
		default:
			r, size := utf8.DecodeRune(d.s[d.i:])
			if r == utf8.RuneError && size == 1 {
				r = 0xdc00 + rune(c) // surrogateescape
			}
			b = appendWTF8(b, r)
			d.i += size
		}
	}
}

// escape decodes the escape at d.i (a backslash) and advances past it.
func (d *decoder) escape() (rune, error) {
	c := d.peek(1)
	if c != 'u' {
		r, ok := unescape[c]
		if !ok {
			return 0, d.fail("Invalid \\escape")
		}
		d.i += 2
		return rune(r), nil
	}
	r, ok := hexVal(d.s[d.i+2:])
	if !ok {
		d.i++ // CPython points at the 'u'
		return 0, d.fail("Invalid \\uXXXX escape")
	}
	d.i += 6
	if r >= 0xd800 && r <= 0xdbff && d.peek(0) == '\\' && d.peek(1) == 'u' {
		lo, ok := hexVal(d.s[d.i+2:])
		if !ok {
			d.i++
			return 0, d.fail("Invalid \\uXXXX escape")
		}
		if lo >= 0xdc00 && lo <= 0xdfff {
			d.i += 6
			return 0x10000 + (r-0xd800)<<10 + (lo - 0xdc00), nil
		}
	}
	return r, nil
}

// appendWTF8 appends r as UTF-8, or a surrogate as its three generalized UTF-8 bytes.
func appendWTF8(b []byte, r rune) []byte {
	if r >= 0xd800 && r <= 0xdfff {
		return append(b, 0xe0|byte(r>>12), 0x80|byte(r>>6)&0x3f, 0x80|byte(r)&0x3f)
	}
	return utf8.AppendRune(b, r)
}
