package jssrc

import "testing"

// Every form that declares a name hides an outer one of the same name; a control statement's block declares none.
func TestBindingsShadow(t *testing.T) {
	for src, want := range map[string]bool{
		"const { u } = s; u;":              true,
		"const [u] = s; u;":                true,
		"const {a: u} = s; u;":             true,
		"let n = 1, {u} = s; u;":           true,
		"const [{a}, ...u] = s; u;":        true,
		"function f({u}) { u; }":           true,
		"function f(a, ...u) { u; }":       true,
		"g(([u]) => { u; });":              true,
		"for (const [k, u] of s) { u; }":   true,
		"o = { draw(u) { u; } };":          true,
		"class P { draw(a, {u}) { u; } }":  true,
		"o = { set v(u) { u; } };":         true,
		"o = { [k](u) { u; } };":           true,
		"try {} catch (u) { u; }":          true,
		"try {} catch ({u}) { u; }":        true,
		"if (u) { u; }":                    false,
		"while (u) { u; }":                 false,
		"for (; u;) { u; }":                false,
		"switch (u) { case 1: u; }":        false,
		"o = { draw(k) { u; } };":          false,
		"const {u: k} = s; u;":             false,
		"const {a = u} = s; u;":            false,
		"for (const [k] of s) { k; } u;":   false,
		"function f({a = u.b}) { u; }":     false,
		"function f(a = u) { u; }":         false,
		"const {a = f(u)} = s; u;":         false,
		"const [a = [u]] = s; u;":          false,
		"o = { draw(a = f(u)) { u; } };":   false,
		"const k = s, m = (u) ? 1 : 2; u;": false,
	} {
		toks := Tokens([]string{"const u = 1;", src})
		bs := Bindings(toks, Match(toks))
		last := 0
		for i, tk := range toks {
			if tk.Kind == Ident && tk.Text == "u" {
				last = i
			}
		}
		b := Lookup(bs, "u", last)
		if got := b == nil || b.At != 1; got != want || !Declares(bs, "u", last) {
			t.Errorf("%s: hidden = %v, want %v", src, got, want)
		}
	}
}
