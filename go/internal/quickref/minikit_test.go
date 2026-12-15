package quickref

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const realKit = "../../../build-n4-module-kit"

// lintHeader is a lint script with a valid header: line 2 description, a Usage line and an Exit line.
func lintHeader(name, desc, exit, scope string) string {
	return "#!/usr/bin/env bash\n# " + name + " — " + desc + "\n# Usage: " + name + " <src-root>\n# Exit: " + exit + "\n" + scope + "\nexit 0\n"
}

// miniKit is a small kit root in a temp directory: the real scaffold inputs (fixtures, templates, which only a
// scaffold change moves), a three-phase BUILD-LOOP.md, nine lints and one guide per name the kinds read. The tests
// that use it do not read the real guides or lints, so another change to those cannot fail them.
func miniKit(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	abs, err := filepath.Abs(realKit)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"fixtures", "templates"} {
		if err := os.Symlink(filepath.Join(abs, n), filepath.Join(root, n)); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel, text string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("BUILD-LOOP.md", "# Loop\n\n## 0. Orient (before touching anything)\n\n## 3. Preview (UI types) — BEFORE compiling `x` [ev: issue #1]\n\n"+
		"### 3.a sub phase\n\n## 4. Build — the ONLY valid build\n")
	guides := map[string]string{
		"dashboard.md":             "`lint-ui-write.sh` `lint-warn-only.sh` `lint-kit-only.sh`\n",
		"structure.md":             "`lint-core.sh`\n",
		"driver-authoring.md":      "`lint-driver-only.sh`\n",
		"background-worker.md":     "`lint-worker-only.sh` `lint-warn-thread.sh`\n",
		"data-access.md":           "`lint-data-only.sh`\n",
		"third-party-libraries.md": "`lint-embed-only.sh`\n",
	}
	all := append(append([]string{}, coreGuides...), "wb-widgets.md")
	for _, k := range Kinds {
		all = append(all, k.Guides...)
	}
	for _, g := range all {
		if _, ok := guides[g]; !ok {
			guides[g] = "\n"
		}
		write("types/"+g, guides[g])
	}
	write("toolbelt/lint-ui-write.sh", lintHeader("lint-ui-write.sh", "FAILs a dashboard write with no save [ev: issue #1] (Campaign 8 PR1)", "0 clean · 1 any FAIL", ""))
	write("toolbelt/lint-core.sh", lintHeader("lint-core.sh", "FAILs a module with no map; WARNs a stale one", "0 clean · 1 any FAIL", ""))
	write("toolbelt/lint-driver-only.sh", lintHeader("lint-driver-only.sh", "FAILs a driver with no ping", "0 clean · 1 any FAIL", ""))
	write("toolbelt/lint-worker-only.sh",
		lintHeader("lint-worker-only.sh", "FAILs a worker over an unbounded queue", "0 clean · 1 any FAIL", ""))
	write("toolbelt/lint-warn-thread.sh",
		lintHeader("lint-warn-thread.sh", "WARNs a new Thread(", "0 clean or WARN-only · 1 any WARN under --strict", ""))
	write("toolbelt/lint-data-only.sh",
		lintHeader("lint-data-only.sh", "FAILs an RPC with no write check", "0 clean · 1 any FAIL", ""))
	write("toolbelt/lint-embed-only.sh",
		lintHeader("lint-embed-only.sh", "FAILs an embedded jar with no licence", "0 clean · 1 any FAIL", ""))
	write("toolbelt/lint-warn-only.sh", lintHeader("lint-warn-only.sh", "WARNs a slow poll", "0 clean · 1 any WARN under --strict", ""))
	write("toolbelt/lint-kit-only.sh", lintHeader("lint-kit-only.sh", "FAILs a kit file", "0 clean · 1 any FAIL", "# Scope: kit"))
	return root
}

func miniCards(t *testing.T) map[string]string {
	t.Helper()
	cards, err := Generate(miniKit(t))
	if err != nil {
		t.Fatal(err)
	}
	return cards
}

// realCheck skips a test that reads the real kit unless QUICKREF_CHECK=1: a change to a lint, a guide or BUILD-LOOP.md
// moves the committed cards, and that must not fail the PR that made it (the drift is advisory, issue #1575).
func realCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("QUICKREF_CHECK") != "1" {
		t.Skip("reads the real kit's guides and lints, which other changes move: set QUICKREF_CHECK=1 to run it " +
			"(ci-local runs `toolbelt/gen-quickref.sh --check` as a WARN)")
	}
}

func line(c, sub string) bool { return strings.Contains(c, sub) }
