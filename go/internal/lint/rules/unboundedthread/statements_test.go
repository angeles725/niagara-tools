package unboundedthread

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// TestHiddenThreads (issue #1799): a subclass of Thread, a statically imported factory and a pool of MAX_VALUE
// threads give one row at the line of the call, like their plain forms.
func TestHiddenThreads(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"plain", "class A { void f() {\nnew Thread().start();\n} }", "2"},
		{"subclass", "class A { static class P extends Thread {}\nvoid f() { new P().start(); } }", "2"},
		{"subclass of a subclass", "class P extends java.lang.Thread {}\nclass Q extends P {}\nclass A { void f() { new Q().start(); } }", "3"},
		{"other class", "class P extends Base {}\nclass A { void f() { new P().start(); } }", ""},
		{"static import", "import static java.util.concurrent.Executors.newCachedThreadPool;\nclass A {\nObject p = newCachedThreadPool();\n}", "3"},
		{"static wildcard", "import static java.util.concurrent.Executors.*;\nclass A {\nObject p = newFixedThreadPool(4);\n}", "3"},
		{"MAX_VALUE pool", "class A {\nObject p = new ThreadPoolExecutor(1, Integer.MAX_VALUE, 1L, u, q);\n}", "2"},
		{"MAX_VALUE scheduled pool", "class A {\nObject p = Executors.newScheduledThreadPool(Integer.MAX_VALUE);\n}", "2"},
		{"MAX_VALUE imported", "import static java.lang.Integer.MAX_VALUE;\nclass A {\nObject p = new java.util.concurrent.ScheduledThreadPoolExecutor(MAX_VALUE);\n}", "3"},
		{"bounded pool", "class A {\nObject p = new ThreadPoolExecutor(1, 8, Long.MAX_VALUE, u, q);\n}", ""},
	} {
		found, err := rule{}.Check(javasrc.NewFile("A.java", strings.Split(tc.src, "\n")))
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
