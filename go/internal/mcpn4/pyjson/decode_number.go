package pyjson

import (
	"fmt"
	"strconv"
)

// maxIntDigits is CPython's default int_max_str_digits: json.loads refuses an int literal with
// more digits with a ValueError.
const maxIntDigits = 4300

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func (d *decoder) digits() {
	for isDigit(d.peek(0)) {
		d.i++
	}
}

// number matches Python's NUMBER_RE -?(0|[1-9]\d*)(\.\d+)?([eE][-+]?\d+)?: an optional part
// that is incomplete is left unconsumed (so "1." stops before the dot).
func (d *decoder) number() (any, error) {
	start := d.i
	if d.peek(0) == '-' {
		d.i++
	}
	switch c := d.peek(0); {
	case c == '0':
		d.i++
	case isDigit(c):
		d.digits()
	default:
		d.i = start
		return nil, d.fail("Expecting value")
	}
	isFloat := false
	if d.peek(0) == '.' && isDigit(d.peek(1)) {
		d.i++
		d.digits()
		isFloat = true
	}
	if c := d.peek(0); c == 'e' || c == 'E' {
		n := 1
		if s := d.peek(1); s == '+' || s == '-' {
			n = 2
		}
		if isDigit(d.peek(n)) {
			d.i += n
			d.digits()
			isFloat = true
		}
	}
	lit := string(d.s[start:d.i])
	if isFloat {
		// A range error still yields Python's result: +-inf past the top, +-0 below the bottom.
		f, _ := strconv.ParseFloat(lit, 64)
		return FloatNumber(f), nil
	}
	n := len(lit)
	if lit[0] == '-' {
		n--
	}
	if n > maxIntDigits {
		return nil, &SyntaxError{Offset: start, Plain: true, Msg: fmt.Sprintf("Exceeds the limit "+
			"(%d digits) for integer string conversion: value has %d digits; use "+
			"sys.set_int_max_str_digits() to increase the limit", maxIntDigits, n)}
	}
	return IntLiteral(lit), nil
}
