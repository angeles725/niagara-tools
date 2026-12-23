package logflood

import (
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// An unbraced guarded statement ends with the block that holds it: a log after that block is not guarded.
func TestGuardEndsWithItsBlock(t *testing.T) {
	src := "class B extends BComponent {\n public void changed(Property p, Context cx) {\n  if (isRunning()) {\n" +
		"   if (value != last) for (int i = 0; i < 2; i++) { x(i); }\n  }\n  log.info(\"changed\");\n }\n}"
	got, err := rule{}.Check(javasrc.NewFile("B.java", strings.Split(src, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, f := range got {
		lines = append(lines, f.Line)
	}
	if !slices.Equal(lines, []int{6}) {
		t.Errorf("rows on lines %v, want [6]", lines)
	}
}
