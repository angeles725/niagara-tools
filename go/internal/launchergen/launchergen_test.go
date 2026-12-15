package launchergen

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const header = "#!/usr/bin/env bash\n# a-tool.sh — the header   \n#\t(tabs and trailing blanks stay)\n\n" +
	"# Usage: a-tool.sh\n"

// kit writes a mini kit: toolbelt/launchers.tsv and one launcher per name, each the header and a hand-edited body.
func kit(t *testing.T, table string, names ...string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "toolbelt"), 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, root, "launchers.tsv", table)
	for _, n := range names {
		put(t, root, n+".sh", header+"set -u\necho hand edited\n")
	}
	return root
}

func put(t *testing.T, root, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "toolbelt", name), []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "toolbelt", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func run(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: func(string) string { return "" }})
	return code, o.String(), e.String()
}

const table = "# comment\n\na-tool\tn4lint\ta-tool\tsymlink\nb-tool\tb-tool\t-\tplain\n"

const directBody = `set -u
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'b-tool: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" b-tool)" || exit 3
exec "$BIN" "$@"
`

func TestRewriteKeepsTheHeaderByteForByteAndReplacesTheBody(t *testing.T) {
	got, err := Rewrite(header+"set -u\necho old\nexec x\n", Row{"b-tool", "b-tool", "", "plain"})
	if err != nil || got != header+directBody {
		t.Fatalf("Rewrite = %q, %v, want the header and %q", got, err, directBody)
	}
	n4, _ := Rewrite(header+"set -u\n", Row{"a-tool", "n4lint", "a-tool", "blank"})
	want := strings.NewReplacer("b-tool)", "n4lint)", "'b-tool:", "'a-tool:", `"$BIN" "$@"`, `"$BIN" a-tool "$@"`,
		"set -u\nhere", "set -u\n\nhere").Replace(header + directBody)
	if n4 != want {
		t.Errorf("an n4lint launcher = %q, want %q", n4, want)
	}
}

func TestRewriteRefusesAFileWithNoHeaderOrNoBody(t *testing.T) {
	for src, want := range map[string]error{"set -u\necho\n": ErrNoHeader, "#!/bin/bash\n# only\n\n": ErrNoBody} {
		if _, err := Rewrite(src, Row{"a", "a", "", "plain"}); err != want {
			t.Errorf("Rewrite(%q) error = %v, want %v", src, err, want)
		}
	}
}

func TestCheckNamesTheDriftedLauncherAndWritesNothing(t *testing.T) {
	root := kit(t, table, "a-tool", "b-tool")
	if code, _, _ := run(root); code != ExitOK {
		t.Fatal("generation failed")
	}
	put(t, root, "b-tool.sh", get(t, root, "b-tool.sh")+"echo hand edit\n")
	before := get(t, root, "b-tool.sh")
	code, out, errs := run("--check", root)
	want := "launchergen: toolbelt/b-tool.sh differs from the table\n" +
		"launchergen: 1 launcher(s) out of date; regenerate: bash build-n4-module-kit/toolbelt/gen-launchers.sh\n"
	if code != ExitDrift || out != "" || errs != want {
		t.Fatalf("check: exit %d out %q err %q, want exit 1 and %q", code, out, errs, want)
	}
	if get(t, root, "b-tool.sh") != before {
		t.Error("--check rewrote a launcher")
	}
}

func TestWriteRewritesListedLaunchersOnlyAndIsIdempotent(t *testing.T) {
	root := kit(t, table, "a-tool", "b-tool", "c-tool")
	code, out, errs := run(root)
	want := "launchergen: rewrote 2 of 2 launchers under " + root + "/toolbelt\n"
	if code != ExitOK || out != want || errs != "" {
		t.Fatalf("write: exit %d out %q err %q", code, out, errs)
	}
	if got := get(t, root, "c-tool.sh"); got != header+"set -u\necho hand edited\n" {
		t.Errorf("a launcher outside the table changed: %q", got)
	}
	if got := get(t, root, "a-tool.sh"); !strings.HasPrefix(got, header+"set -u\n# Resolve symlinks") {
		t.Errorf("a-tool.sh = %q", got)
	}
	if info, _ := os.Stat(filepath.Join(root, "toolbelt", "a-tool.sh")); info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v, want 0755 kept", info.Mode().Perm())
	}
	code, out, _ = run(root)
	if want := "launchergen: rewrote 0 of 2 launchers under " + root + "/toolbelt\n"; code != ExitOK || out != want {
		t.Errorf("second run: exit %d out %q, want %q", code, out, want)
	}
	code, out, errs = run("--check", root)
	if code != ExitOK || out != "launchergen: the 2 listed launchers match toolbelt/launchers.tsv\n" || errs != "" {
		t.Errorf("check: exit %d out %q err %q", code, out, errs)
	}
}

func TestUsageErrorsExitTwoAndWriteNothing(t *testing.T) {
	root := kit(t, table, "a-tool", "b-tool")
	before := get(t, root, "a-tool.sh")
	for _, args := range [][]string{{"--bogus"}, {root, root}, {""}, {"--check", "-x", root}} {
		code, out, errs := run(args...)
		if code != ExitUsage || out != "" || errs != usage {
			t.Errorf("%q: exit %d out %q err %q, want exit 2 and the usage line", args, code, out, errs)
		}
	}
	if get(t, root, "a-tool.sh") != before {
		t.Error("a usage error rewrote a launcher")
	}
}

func TestEnvironmentErrorsExitThreeAndWriteNothing(t *testing.T) {
	bad := map[string]string{
		"fields":    "a-tool\tn4lint\ta-tool\n",
		"lead":      "a-tool\tn4lint\ta-tool\tfancy\n",
		"name":      "a tool\tn4lint\ta-tool\tplain\n",
		"duplicate": "a-tool\tn4lint\t-\tplain\na-tool\tn4lint\t-\tplain\n",
		"empty":     "# nothing listed\n",
	}
	const pre = "launchergen: toolbelt/launchers.tsv: "
	want := map[string]string{
		"fields":    pre + "line 1: want 4 tab-separated fields (name binary args lead), got 3\n",
		"lead":      pre + "line 1: unknown lead \"fancy\"\n",
		"name":      pre + "line 1: name \"a tool\" and binary \"n4lint\" must be plain words\n",
		"duplicate": pre + "line 2: a-tool is already listed on line 1\n",
		"empty":     pre + "no launcher is listed\n",
	}
	for k, tbl := range bad {
		root := kit(t, tbl, "a-tool")
		if code, out, errs := run("--check", root); code != ExitEnv || out != "" || errs != want[k] {
			t.Errorf("%s: exit %d out %q err %q, want exit 3 and %q", k, code, out, errs, want[k])
		}
	}
	root := kit(t, table, "a-tool") // b-tool.sh is listed but missing
	code, out, errs := run(root)
	if code != ExitEnv || out != "" || !strings.HasPrefix(errs, "launchergen: open "+root+"/toolbelt/b-tool.sh") {
		t.Errorf("missing launcher: exit %d out %q err %q", code, out, errs)
	}
	if got := get(t, root, "a-tool.sh"); got != header+"set -u\necho hand edited\n" {
		t.Errorf("an environment error wrote a launcher: %q", got)
	}
	code, out, errs = run(t.TempDir())
	if code != ExitEnv || out != "" || !strings.Contains(errs, "launchers.tsv: no such file") {
		t.Errorf("no table: exit %d out %q err %q", code, out, errs)
	}
}

// The real toolbelt must match its table, so a hand edit of a generated body fails `go test` in CI too.
func TestTheRealToolbeltMatchesItsTable(t *testing.T) {
	root := filepath.Join("..", "..", "..", "build-n4-module-kit")
	if code, out, errs := run("--check", root); code != ExitOK {
		t.Fatalf("exit %d out %q err %q; fix: bash build-n4-module-kit/toolbelt/gen-launchers.sh", code, out, errs)
	}
}
