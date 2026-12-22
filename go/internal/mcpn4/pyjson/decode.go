package pyjson

import (
	"fmt"
)

// SyntaxError is a json.loads ValueError: the input is not a JSON document. Msg is CPython's
// wording and Offset the byte it points at (see PyText). Plain marks a ValueError raised
// without a position (the int digit limit).
type SyntaxError struct {
	Offset int
	Msg    string
	Plain  bool
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("pyjson: %s at offset %d", e.Msg, e.Offset)
}

// Unmarshal returns json.loads(data) as nil, bool, string, Number, []any or *Object.
//
// Input bytes that are not valid UTF-8 are read as Python's stdin reads them in UTF-8 mode
// (surrogateescape): inside a string each such byte b becomes the lone surrogate U+DC00+b,
// stored as WTF-8; outside a string it is a syntax error. Nesting depth is not limited, where
// CPython would raise RecursionError (not a ValueError) on very deep input.
func Unmarshal(data []byte) (any, error) {
	d := decoder{s: data}
	d.skipWS()
	v, err := d.value()
	if err != nil {
		return nil, err
	}
	d.skipWS()
	if d.i != len(d.s) {
		return nil, d.fail("Extra data")
	}
	return v, nil
}

type decoder struct {
	s []byte
	i int
}

func (d *decoder) fail(msg string) error { return &SyntaxError{Offset: d.i, Msg: msg} }

// skipWS skips JSON whitespace only: space, tab, LF, CR (not FF, VT or Unicode spaces).
func (d *decoder) skipWS() {
	for d.i < len(d.s) {
		switch d.s[d.i] {
		case ' ', '\t', '\n', '\r':
			d.i++
		default:
			return
		}
	}
}

func (d *decoder) peek(off int) byte {
	if d.i+off < len(d.s) {
		return d.s[d.i+off]
	}
	return 0
}

// literal consumes word when the input continues with it.
func (d *decoder) literal(word string) bool {
	if len(d.s)-d.i >= len(word) && string(d.s[d.i:d.i+len(word)]) == word {
		d.i += len(word)
		return true
	}
	return false
}

func (d *decoder) value() (any, error) {
	switch c := d.peek(0); {
	case c == '{':
		return d.object()
	case c == '[':
		return d.array()
	case c == '"':
		return d.str()
	case d.literal("null"):
		return nil, nil
	case d.literal("true"):
		return true, nil
	case d.literal("false"):
		return false, nil
	case d.literal("NaN"):
		return FloatNumber(nan), nil
	case d.literal("Infinity"):
		return FloatNumber(posInf), nil
	case d.literal("-Infinity"):
		return FloatNumber(negInf), nil
	case c == '-' || c >= '0' && c <= '9':
		return d.number()
	}
	return nil, d.fail("Expecting value")
}

func (d *decoder) object() (any, error) {
	o := NewObject()
	d.i++
	d.skipWS()
	if d.peek(0) == '}' {
		d.i++
		return o, nil
	}
	comma := -1 // offset of the comma before this member, if any
	for {
		if d.peek(0) != '"' {
			if comma >= 0 && d.peek(0) == '}' {
				d.i = comma
				return nil, d.fail("Illegal trailing comma before end of object")
			}
			return nil, d.fail("Expecting property name enclosed in double quotes")
		}
		k, err := d.str()
		if err != nil {
			return nil, err
		}
		d.skipWS()
		if d.peek(0) != ':' {
			return nil, d.fail("Expecting ':' delimiter")
		}
		d.i++
		d.skipWS()
		v, err := d.value()
		if err != nil {
			return nil, err
		}
		o.Set(k.(string), v)
		d.skipWS()
		switch d.peek(0) {
		case '}':
			d.i++
			return o, nil
		case ',':
			comma = d.i
			d.i++
			d.skipWS()
		default:
			return nil, d.fail("Expecting ',' delimiter")
		}
	}
}

func (d *decoder) array() (any, error) {
	items := []any{}
	d.i++
	d.skipWS()
	if d.peek(0) == ']' {
		d.i++
		return items, nil
	}
	comma := -1 // offset of the comma before this item, if any
	for {
		if comma >= 0 && d.peek(0) == ']' {
			d.i = comma
			return nil, d.fail("Illegal trailing comma before end of array")
		}
		v, err := d.value()
		if err != nil {
			return nil, err
		}
		items = append(items, v)
		d.skipWS()
		switch d.peek(0) {
		case ']':
			d.i++
			return items, nil
		case ',':
			comma = d.i
			d.i++
			d.skipWS()
		default:
			return nil, d.fail("Expecting ',' delimiter")
		}
	}
}
