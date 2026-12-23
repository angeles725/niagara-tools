package arbitraryord

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// TestStatements (issue #1799): the argument of BOrd.make is judged whole: a request read nested in it, a line
// break and a static import change nothing.
func TestStatements(t *testing.T) {
	const in = "class A {\n  void f(WebOp req, String o) {\n    %s\n  }\n}"
	for _, tc := range []struct{ name, imp, body, want string }{
		{"plain", "", "BOrd.make(o);", "4"},
		{"request read", "", `BOrd.make(req.getParameter("o"));`, "4"},
		{"request read after a prefix", "", `BOrd.make(BASE + req.getRequest().getParameter("o"));`, "4"},
		{"break after BOrd", "", "BOrd\n.make(o);", "4"},
		{"break in the argument", "", "BOrd.make(\no);", "4"},
		{"static import", "import static javax.baja.naming.BOrd.make;", "make(o);", "4"},
		{"static wildcard", "import static javax.baja.naming.BOrd.*;", "make(o);", "4"},
		{"constant", "", `BOrd.make("slot:/a");`, ""},
		{"station value", "", "BOrd.make(point.getSlotPath());", ""},
		{"own make", "", "make(o);", ""},
		{"wrapped proven value", "", "if (o.contains(\"..\")) return;\nString ord = BASE + o;\nBOrd.make(\nord);", ""},
	} {
		src := tc.imp + "\n" + fmt.Sprintf(in, tc.body)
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
