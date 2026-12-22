package bqlconcat

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// TestStatements (issue #1799): a query is judged over its whole statement.
func TestStatements(t *testing.T) {
	const in = "class A {\n  void f(String name, int n) {\n    %s\n  }\n}"
	for _, tc := range []struct{ name, imp, body, want string }{
		{"plain", "", `q = "bql:select * from x where n='" + name + "'";`, "4"},
		{"two lines", "", "q = \"station:|slot:/|bql:select * from x where n='\"\n+ name + \"'\";", "4"},
		{"anchor on the second line", "", "q = BqlQuery.make(\n\"bql:select \" + name);", "5"},
		{"only BqlQuery.make holds the anchor", "", "q = BqlQuery.make(\n\"select '\" + name);", "4"},
		{"String.format", "", `q = String.format("bql:select * from x where n='%s'", name);`, "4"},
		{"format over two lines", "", "q = String.format(\n\"bql:select %s\", name);", "5"},
		{"static format", "import static java.lang.String.format;", `q = format("bql:select %s", name);`, "4"},
		{"static BqlQuery.make", "import static javax.baja.bql.BqlQuery.make;", `q = make("select '" + name);`, "4"},
		{"neql", "", `q = "neql:n:name='" + name + "'";`, "4"},
		{"format of numbers", "", `q = String.format("bql:select top %d * from x", n);`, ""},
		{"number over two lines", "", "q = \"bql:select top \"\n+ n;", ""},
		{"literals over two lines", "", "q = \"bql:select *\"\n+ \" from x\";", ""},
		{"format without values", "", `q = String.format("bql:select * from x");`, ""},
		{"concat in the next statement", "", `q = "bql:select * from x"; log("a " + name);`, ""},
	} {
		src := tc.imp + "\n" + fmt.Sprintf("%s", strings.Replace(in, "%s", tc.body, 1))
		found, err := rule{}.Check(javasrc.NewFile("A.java", strings.Split(src, "\n")))
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, f := range found {
			lines = append(lines, fmt.Sprint(f.Line))
		}
		if got := strings.Join(lines, " "); got != tc.want {
			t.Errorf("%s: rows at lines %q, want %q", tc.name, got, tc.want)
		}
	}
}
