package linescan

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

func TestReachAndDeclared(t *testing.T) {
	toks := javasrc.Tokens([]string{"class A { void a() { b(); this.c(); x.d(); } void b() { e(); } void c() {} void d() {} void e() {} void f() { e(); } }",
		"class B { void a() {} void c() {} }"})
	decls := javasrc.Decls(toks)
	idx := map[string]int{}
	for i, d := range decls {
		idx[d.Class+"."+d.Name] = i
	}
	got := Reach(toks, decls, []int{idx["A.a"]})
	for _, n := range []string{"A.a", "A.b", "A.c", "A.e"} {
		if r, ok := got[idx[n]]; !ok || r != idx["A.a"] {
			t.Errorf("Reach: %s = %v, %v; want reached from A.a", n, r, ok)
		}
	}
	for _, n := range []string{"A.d", "A.f", "B.c"} {
		if _, ok := got[idx[n]]; ok {
			t.Errorf("Reach: %s reached, want not (a call on another receiver, an unreached method, another class)", n)
		}
	}
	d := Declared(javasrc.Tokens([]string{"BComponent c = x; List<String> names; int[] a; void f(String s, BFolder f) { return y; }"}))
	if d["c"] != "BComponent" || d["names"] != "<>" || d["a"] != "<>" || d["s"] != "String" || d["f"] != "BFolder" || d["y"] != "" {
		t.Errorf("Declared = %v", d)
	}
}
