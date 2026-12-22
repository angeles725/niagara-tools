package timers

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// Each testdata/<case>.txt is one tests/lint-timers.bats case (or an edge case), first recorded from the
// bash lint-timers.sh it replaces and since rewritten with -update for each declared difference of the
// port (the lint-timers.sh header lists them): "-- root --" (the root, relative to the tree), "-- want --"
// ("exit <n>" then the exact stdout, with the tree's absolute path written @DIR@) and one "-- <path> --"
// section per file of the tree.
type golden struct {
	root, want string
	files      map[string]string
}

func readGolden(t *testing.T, path string) golden {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	g := golden{files: map[string]string{}}
	name := ""
	var body strings.Builder
	flush := func() {
		switch name {
		case "":
		case "root":
			g.root = strings.TrimSuffix(body.String(), "\n")
		case "want":
			g.want = body.String()
		default:
			g.files[name] = body.String()
		}
		body.Reset()
	}
	for _, ln := range strings.SplitAfter(string(data), "\n") {
		if strings.HasPrefix(ln, "-- ") && strings.HasSuffix(ln, " --\n") {
			flush()
			name = strings.TrimSuffix(strings.TrimPrefix(ln, "-- "), " --\n")
			continue
		}
		body.WriteString(ln)
	}
	flush()
	return g
}

// runLint runs lint-timers through the engine as the wrapper does and returns "exit <n>\n" + stdout and stderr.
func runLint(t *testing.T, args ...string) (string, string) {
	t.Helper()
	var o, e bytes.Buffer
	code := lint.Command(Spec())(append([]string{ID}, args...), cli.Stdio{Out: &o, Err: &e})
	return "exit " + string(rune('0'+code)) + "\n" + o.String(), e.String()
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for p, text := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// update rewrites the want section of every golden case from the current output (go test -run TestGolden
// -update); review the diff: every changed row must be a declared difference.
var update = flag.Bool("update", false, "rewrite the want section of the golden cases")

// TestGolden: every case prints its exact stdout and exit code, and nothing on stderr.
func TestGolden(t *testing.T) {
	paths, _ := filepath.Glob("testdata/*.txt")
	if len(paths) < 60 {
		t.Fatalf("found %d golden cases, want every bats case (>= 60)", len(paths))
	}
	for _, p := range paths {
		t.Run(strings.TrimSuffix(filepath.Base(p), ".txt"), func(t *testing.T) {
			g := readGolden(t, p)
			dir := writeTree(t, g.files)
			got, stderr := runLint(t, filepath.Join(dir, g.root))
			got = strings.ReplaceAll(got, dir, "@DIR@")
			if *update && got != g.want {
				rewriteWant(t, p, g.want, got)
				return
			}
			if got != g.want || stderr != "" {
				t.Errorf("stderr %q\ngot\n%s\nwant\n%s", stderr, got, g.want)
			}
		})
	}
}

// rewriteWant replaces the want section of golden file p.
func rewriteWant(t *testing.T, p, old, got string) {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "-- want --\n"+old, "-- want --\n"+got, 1)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestDiscardedLastLine: a discarded schedule on a last line with no "\n" is reported like any other
// (the bash loop read lines with `read`, which skipped that line: a declared difference of the port).
func TestDiscardedLastLine(t *testing.T) {
	const head = "class A {\n  void a() { Clock.schedule(this, null, x, null); }\n"
	for name, tail := range map[string]string{
		"terminated":   "  void b() { Clock.schedule(this, null, x, null); } }\n",
		"unterminated": "  void b() { Clock.schedule(this, null, x, null); } }",
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeTree(t, map[string]string{"A.java": head + tail})
			got, _ := runLint(t, dir)
			got = strings.ReplaceAll(got, dir, "@DIR@")
			const discard = "  Clock.schedule result is discarded — assign it to a Clock.Ticket field\n"
			want := "exit 1\nFAIL  discarded-ticket  @DIR@/A.java:2" + discard + "FAIL  discarded-ticket  @DIR@/A.java:3" + discard +
				"WARN  timer-ticket  @DIR@/A.java:2  schedules a Clock ticket but has no stopped() override to cancel it -- a stop and start in quick succession of the ticket's component can leave the old one beside the new one\n"
			if got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// TestArgs: the argument contract of lint-timers.sh (exactly one root, no flags, usage exits 2).
func TestArgs(t *testing.T) {
	dir := writeTree(t, map[string]string{"x.txt": "", "A.java": "class A {}\n"})
	file := filepath.Join(dir, "x.txt")
	empty := t.TempDir()
	for _, tc := range []struct {
		args     []string
		out, err string
	}{
		{nil, "exit 2\n", "usage: lint-timers.sh <java-root>\n"},
		{[]string{dir, dir}, "exit 2\n", "lint-timers: unexpected argument: " + dir + "\nusage: lint-timers.sh <java-root>\n"},
		{[]string{"-h"}, "exit 0\nusage: lint-timers.sh <java-root>\n", ""},
		{[]string{"--strict"}, "exit 2\n", "lint-timers: unknown option: --strict\nusage: lint-timers.sh <java-root>\n"},
		{[]string{file}, "exit 3\n", "lint-timers: not a directory: " + file + "\n"},
		{[]string{dir}, "exit 0\n", ""},
		{[]string{empty}, "exit 3\nERROR  lint-timers  " + empty + "  no *.java sources found (wrong path or empty source tree)\n", ""},
	} {
		if out, err := runLint(t, tc.args...); out != tc.out || err != tc.err {
			t.Errorf("args %q: got %q %q, want %q %q", tc.args, out, err, tc.out, tc.err)
		}
	}
}

// TestUnreadablePermissions: a module-permissions.xml that cannot be read prints the bash message and stops
// the run at that file with exit 3, as the lint-timers.sh header documents. The bash `exit 3` ran inside the
// $(perms_grant) subshell and failed open (the run went on and could exit 0); this port keeps the contract.
func TestUnreadablePermissions(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root")
	}
	dir := writeTree(t, map[string]string{
		"m/module-permissions.xml": "<permissions/>\n",
		"m/src/BX.java": "public class BX extends BComponent {\n" +
			"  ExecutorService e = Executors.newSingleThreadExecutor(factory);\n}\n",
	})
	perms := filepath.Join(dir, "m/module-permissions.xml")
	if err := os.Chmod(perms, 0); err != nil {
		t.Fatal(err)
	}
	out, err := runLint(t, filepath.Join(dir, "m/src"))
	if want := "lint-timers: cannot read " + perms + ": awk: fatal: cannot open file `" + perms + "' for reading: Permission denied\n"; out != "exit 3\n" || err != want {
		t.Errorf("got %q %q, want exit 3 and %q", out, err, want)
	}
}

func TestBlankStr(t *testing.T) {
	for in, want := range map[string]string{
		`log("a.cancel()"); b.cancel();`: `log(""); b.cancel();`,
		`c = '\''; d = "x\"y";`:          `c = ''; d = "";`,
		`no literals`:                    `no literals`,
	} {
		if got := javasrc.BlankLine(in); got != want {
			t.Errorf("javasrc.BlankLine(%q) = %q, want %q", in, got, want)
		}
	}
}
