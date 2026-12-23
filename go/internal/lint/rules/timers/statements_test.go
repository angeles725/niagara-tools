package timers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

func rowsOf(t *testing.T, src string) string {
	t.Helper()
	found, err := rule{}.CheckTree([]*javasrc.File{javasrc.NewFile(t.TempDir()+"/A.java", strings.Split(src, "\n"))})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range found {
		out = append(out, fmt.Sprintf("%v %s %d", f.Severity, f.Check, f.Line))
	}
	return strings.Join(out, "; ")
}

// TestSameRowsAsPlainForm (issue #1799): a line break inside a call or a static import changes no row.
func TestSameRowsAsPlainForm(t *testing.T) {
	const timer = "%s\nclass BX extends BComponent {\n  public void started() throws Exception {\n    %s\n  }\n}\n"
	const thread = "%s\nclass BX extends BComponent {\n  static class P extends Thread {}\n  void go() {\n    %s\n  }\n}\n"
	for _, tc := range []struct{ name, frame, plain, imp, body string }{
		{"line break after Clock", timer, "Clock.schedulePeriodically(this, t, tick, null);", "",
			"Clock\n.schedulePeriodically(this, t, tick, null);"},
		{"static import", timer, "Clock.schedulePeriodically(this, t, tick, null);",
			"import static javax.baja.sys.Clock.schedulePeriodically;", "schedulePeriodically(this, t, tick, null);"},
		{"static wildcard import", timer, "Clock.schedule(this, t, tick, null);",
			"import static javax.baja.sys.Clock.*;", "schedule(this, t, tick, null);"},
		{"executor over two lines", thread, "Executors.newCachedThreadPool();", "", "Executors\n.newCachedThreadPool();"},
		{"executor static import", thread, "Executors.newCachedThreadPool();",
			"import static java.util.concurrent.Executors.newCachedThreadPool;", "newCachedThreadPool();"},
		{"subclass of Thread", thread, "new Thread().start();", "", "new P().start();"},
	} {
		plain := rowsOf(t, fmt.Sprintf(tc.frame, "", tc.plain))
		if plain == "" {
			t.Fatalf("%s: the plain form gives no row", tc.name)
		}
		if got := rowsOf(t, fmt.Sprintf(tc.frame, tc.imp, tc.body)); got != plain {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, plain)
		}
	}
}

// TestOwnMethodShadowsWildcard: a method the class declares is not the statically imported one.
func TestOwnMethodShadowsWildcard(t *testing.T) {
	src := "import static javax.baja.sys.Clock.*;\nclass A {\n  void schedule(int a) {}\n  void go() { schedule(1); }\n}\n"
	if got := rowsOf(t, src); got != "" {
		t.Errorf("got %q, want no row", got)
	}
}
