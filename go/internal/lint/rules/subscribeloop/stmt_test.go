package subscribeloop

import (
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// A loop whose body is an unbraced if ends with the block that holds it; a truncated file is read, not crashed on.
func TestLoopBodyStaysInItsBlock(t *testing.T) {
	for name, c := range map[string]struct {
		src   string
		lines []int
	}{
		"subscribe after the block":      {"class A {\n void a(Subscriber s) {\n  if (s != null) {\n   for (Object c : list) if (c != null) { log(c); }\n  }\n  s.subscribe(one, 1);\n }\n}", nil},
		"subscribe in the unbraced body": {"class A {\n void a(Subscriber s) {\n  for (Object c : list) if (c != null) { s.subscribe(c, 1); }\n }\n}", []int{3}},
		"unclosed condition":             {"class A {\n void f() {\n  for (;;) { subscribe(a); if (n > MAX", []int{3}},
		"unclosed loop":                  {"class A {\n void f() {\n  for (;;) { if (n > MAX) { subscribe(a);", []int{3}},
	} {
		got, err := rule{}.Check(javasrc.NewFile("A.java", strings.Split(c.src, "\n")))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var lines []int
		for _, f := range got {
			lines = append(lines, f.Line)
		}
		if !slices.Equal(lines, c.lines) {
			t.Errorf("%s: rows on lines %v, want %v", name, lines, c.lines)
		}
	}
}
