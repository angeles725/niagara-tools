package jssrc

import (
	"strings"
	"testing"
)

// TestSlashAfter: what a / means after a property name, a ")" and a "}".
func TestSlashAfter(t *testing.T) {
	for _, tc := range []struct {
		src   string
		regex bool
	}{
		{`a.return / 2 / b`, false},
		{`a?.in / 2 / b`, false},
		{`this.#case / 2 / b`, false},
		{`x = a.if(q) / 2 / b`, false},
		{`x = f(q) / 2 / b`, false},
		{`x = (a + 1) / 2 / b`, false},
		{`if (q) /a"/.test(q)`, true},
		{`if (f(a, (b))) /a"/.test(q)`, true},
		{`while (q) /a"/.test(q)`, true},
		{`for (;;) /a"/.test(q)`, true},
		{`for await (x of y) /a"/.test(x)`, true},
		{`with (o) /a"/.test(q)`, true},
		{"if (q) { f(); }\n/a\"/.test(q)", true},
		{"function g() {}\n/a\"/.test(q)", true},
		{"else {}\n/a\"/.test(q)", true},
		{"x = () => {}\n/a\"/.test(q)", true},
		{"{ a(); } /a\"/.test(q)", true},
		{"switch (x) { case 1: {} /a\"/.test(q) }", true},
		{`x = {} / 2 / b`, false},
		{`x = {a: {}} / 2 / b`, false},
		{`x = f({a: 1}, {} / 2 / b)`, false},
		{`x = c ? d : ({} / 2 / b)`, false},
		{`return {a: 1} / 2 / b`, false},
		{"t = `${ {a: 1} / 2 / b }`", false},
		{"t = `${ /a\"/.source }`", true},
	} {
		toks := Tokens(strings.Split(tc.src, "\n"))
		regex := false
		for _, tok := range toks {
			regex = regex || tok.Kind == Regex
			for _, sub := range tok.Subs {
				for _, st := range sub {
					regex = regex || st.Kind == Regex
				}
			}
		}
		if regex != tc.regex {
			t.Errorf("%q: regex %v, want %v: %s", tc.src, regex, tc.regex, show(toks))
		}
	}
}

// TestExprPropertyKeyword: a property named like a keyword ends an expression, so the next line's name
// starts a new statement.
func TestExprPropertyKeyword(t *testing.T) {
	toks := Tokens([]string{`x = a.return`, `y = 1`})
	if got := Expr(toks, 2); got != 5 {
		t.Errorf("Expr = %d (%s), want 5", got, show(toks))
	}
}
