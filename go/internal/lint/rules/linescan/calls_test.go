package linescan

import (
	"regexp"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

func TestArgs(t *testing.T) {
	for src, want := range map[string]int{"f()": 0, "f(a)": 1, "f(a, g(b, c), new int[]{1, 2})": 3, "f(a, b": 2} {
		toks := javasrc.Tokens([]string{src})
		if got := Args(toks, 1); got != want {
			t.Errorf("Args(%q) = %d, want %d", src, got, want)
		}
	}
}

func TestWaivedAbove(t *testing.T) {
	marker := regexp.MustCompile(`x-ok:[ \t]+\S`)
	f := javasrc.NewFile("A.java", []string{"// x-ok: why", "@Override", "void a() {}", "// x-ok:", "void b() {}", "int c; // x-ok: why", "void d() {}"})
	for _, tc := range []struct {
		line int
		skip bool
		want bool
	}{{2, true, true}, {2, false, false}, {4, true, false}, {6, true, false}, {0, true, false}} {
		if got := WaivedAbove(f, tc.line, marker, tc.skip); got != tc.want {
			t.Errorf("WaivedAbove(line %d, skip %v) = %v, want %v", tc.line, tc.skip, got, tc.want)
		}
	}
}
