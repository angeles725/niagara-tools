package linescan

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

const helperSrc = `class A {
  void a(int x) {
    one(x); this.two(x, x); two(x); over(); many(x, x, x); pub(); a(x);
    other.one(x); new one(x); stat.one(x);
  }
  private void one(int x) { deep(); }
  private void two(int x) {}
  private void two(int x, int y) {}
  private void over(int x) {}
  private void many(int x, int... more) {}
  public void pub() {}
  private void deep() {}
  private static class In { private void one(int x) {} private void over() {} }
  void b() { new A() { private void over() {} }; over(); }
  private void twin(String s) {}
  private void twin(Integer i) {}
  void c() { twin(null); }
}`

func TestHelpers(t *testing.T) {
	toks := javasrc.Tokens([]string{helperSrc})
	decls := javasrc.Decls(toks)
	of := func(name string) []string {
		for i, d := range decls {
			if d.Class == "A" && d.Name == name {
				var out []string
				for _, h := range Helpers(toks, decls, i) {
					out = append(out, fmt.Sprintf("%s/%d", decls[h.Decl].Name, len(decls[h.Decl].Params)))
				}
				return out
			}
		}
		return nil
	}
	// one level; the overload of the argument count; a varargs helper; not a public method, not itself, not a call on another receiver.
	if got, want := of("a"), []string{"one/1", "two/2", "two/1", "many/2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Helpers(a) = %v, want %v", got, want)
	}
	// a same-named method of an inner or anonymous class is no helper; two overloads of one count are not told apart.
	if got := of("b"); got != nil {
		t.Errorf("Helpers(b) = %v, want none", got)
	}
	if got := of("c"); got != nil {
		t.Errorf("Helpers(c) = %v, want none", got)
	}
}

func TestUnchecked(t *testing.T) {
	toks := javasrc.Tokens([]string{`class A {
  void early() { w(); ok(); w(); }
  void inHelper() { gate(); w(); }
  private void w() {}
  private void gate() { ok(); }
}`})
	decls := javasrc.Decls(toks)
	check := func(k int) bool { return toks[k].Text == "ok" }
	var got []int
	for i := range decls[:2] {
		got = append(got, len(Unchecked(toks, decls, i, check)))
	}
	// early: the call before the check only; inHelper: the gate call itself, not the call after it.
	if !reflect.DeepEqual(got, []int{1, 1}) {
		t.Errorf("Unchecked = %v, want [1 1]", got)
	}
}
