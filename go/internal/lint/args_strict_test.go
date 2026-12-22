package lint_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules"
)

// Issue #1789: through the registered command, --strict counts in any position and no argument is dropped.

func n4lint(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := lint.Command(rules.All()...)(args, cli.Stdio{Out: &out, Err: &errOut})
	return code, out.String(), errOut.String()
}

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// Each rule warns on its own tree, so only --strict makes it exit 1.
func TestStrictCountsInAnyPosition(t *testing.T) {
	js := write(t, map[string]string{"a.js": "var s = new baja.Subscriber();\n"})
	ctx := write(t, map[string]string{"A.java": "class A { void f(){ c.set(p, v, null); } }\n"})
	for _, tc := range []struct {
		rule, root string
	}{
		{"lint-subscribe-js", js},        // First
		{"lint-null-context-write", ctx}, // Leading
	} {
		code, plain, _ := n4lint(tc.rule, tc.root)
		if code != 0 || !strings.HasPrefix(plain, "WARN  "+tc.rule) {
			t.Fatalf("%s without --strict: exit %d out %q, want a WARN and 0", tc.rule, code, plain)
		}
		for _, args := range [][]string{{tc.rule, "--strict", tc.root}, {tc.rule, tc.root, "--strict"}} {
			if code, out, errOut := n4lint(args...); code != 1 || strings.Replace(out, "FAIL", "WARN", 1) != plain || errOut != "" {
				t.Errorf("%q: exit %d out %q err %q, want 1, %q and no stderr", args, code, out, errOut, plain)
			}
		}
	}
	// A rule list (Each) reads the flag after the roots too.
	list := []string{"lint-subscribe-js,lint-subscribe-js", js, "--strict"}
	if code, _, errOut := n4lint(list...); code != 1 || errOut != "" {
		t.Errorf("%q: exit %d err %q, want 1 and no stderr", list, code, errOut)
	}
}

// Trailing and FileFirst rules take the flag on the other side of their usage line as well.
func TestStrictBothSides(t *testing.T) {
	root := write(t, map[string]string{"src/A.java": "class A {}\n", "manual.md": "# m\n"})
	src, manual := filepath.Join(root, "src"), filepath.Join(root, "manual.md")
	for _, pair := range [][2][]string{
		{{"lint-servlet", src, "--strict"}, {"lint-servlet", "--strict", src}},
		{{"lint-manual-labels", "--strict", manual, src}, {"lint-manual-labels", manual, src, "--strict"}},
	} {
		wantCode, wantOut, wantErr := n4lint(pair[0]...)
		if code, out, errOut := n4lint(pair[1]...); code != wantCode || out != wantOut || errOut != wantErr {
			t.Errorf("%q: exit %d out %q err %q, want %d %q %q as %q", pair[1], code, out, errOut, wantCode, wantOut, wantErr, pair[0])
		}
	}
}

// A second folder is refused by name; a rule that checks one folder does not drop it.
func TestSecondOperandRefused(t *testing.T) {
	ok := write(t, map[string]string{"A.java": "class A {}\n", "a.js": "var x;\n"})
	bad := write(t, map[string]string{"A.java": `@NiagaraProperty(name = "en", type = "boolean", defaultValue = "1")` + "\nclass A {}\n"})
	if code, _, _ := n4lint("lint-slot-default-type", bad); code != 1 {
		t.Fatalf("bad tree alone: exit %d, want 1", code)
	}
	for _, tc := range []struct {
		args         []string
		extra, usage string
	}{
		{[]string{"lint-slot-default-type", ok, bad}, bad, "usage: lint-slot-default-type.sh <src-root>\n"},               // Raw
		{[]string{"lint-slot-default-type", ok, "--strict"}, "--strict", "usage: lint-slot-default-type.sh <src-root>\n"}, // Raw has no --strict
		{[]string{"lint-subscribe-js", ok, bad}, bad, "usage: lint-subscribe-js.sh [--strict] <src-root>\n"},              // First
		{[]string{"lint-null-context-write", ok, bad}, bad, "usage: lint-null-context-write.sh [--strict] <src-root>\n"},  // Leading
		{[]string{"lint-subscribe-js", "--strict", ok, bad}, bad, "usage: lint-subscribe-js.sh [--strict] <src-root>\n"},  // First
		{[]string{"lint-structure", ok, "--rule", "L15"}, "--rule", "usage: lint-structure.sh <module-root>\n"},           // Raw, late option
	} {
		want := tc.args[0] + ": unexpected argument: " + tc.extra + "\n" + tc.usage
		if code, out, errOut := n4lint(tc.args...); code != 3 || out != "" || errOut != want {
			t.Errorf("%q: exit %d out %q err %q, want 3, no stdout and %q", tc.args, code, out, errOut, want)
		}
	}
}

// A folder really named --strict is given as ./--strict.
func TestDotSlashStrictIsAPath(t *testing.T) {
	root := write(t, map[string]string{"--strict/a.js": "var x;\n"})
	t.Chdir(root)
	if code, out, errOut := n4lint("lint-subscribe-js", "./--strict"); code != 0 || out != "" || errOut != "" {
		t.Errorf("./--strict: exit %d out %q err %q, want 0 and nothing", code, out, errOut)
	}
}
