package ordtargetcontext

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// A line of a text block is text, not a waiver comment, even when it starts with "//".
func TestTextBlockLineIsNoWaiver(t *testing.T) {
	src := "class A {\n boolean f(BOrd ord) {\n  String s = \"\"\"\n// ord-context-ok: text\"\"\";\n" +
		"  return ord.resolve(null).canRead();\n }\n}"
	got, err := rule{}.Check(javasrc.NewFile("A.java", strings.Split(src, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Line != 5 || got[0].Severity == lint.Advisory {
		t.Errorf("rows %+v, want one unwaived row on line 5", got)
	}
}
