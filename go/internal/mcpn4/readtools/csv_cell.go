package readtools

import "regexp"

// plainNumber is a cell a spreadsheet reads as a number: an optional sign, digits with an
// optional decimal part or exponent. Such a cell (a reading of -3.5) is exported as it is.
var plainNumber = regexp.MustCompile(`^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?$`)

// textCell is c as a cell of an export file. A cell that starts with =, +, -, @, a tab or a
// carriage return would be read as a formula by a spreadsheet, so it is prefixed with ' (shown
// as text) unless it is a plain number. Every export file writes its cells through csvLine,
// which calls this, so the export paths share one rule.
func textCell(c string) string {
	if c == "" || plainNumber.MatchString(c) {
		return c
	}
	switch c[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + c
	}
	return c
}
