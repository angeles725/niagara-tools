package kitmatrix

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const modulesJSON = `{"rows":[
 {"type":"alpha","scaffold":"alpha","templates":["templates/alpha"],"guides":["types/alpha.md"],
  "tests":["tests/a.bats"],"proof":{"level":"live","what":"station test","file":"proof.md","contains":"3 passed"},
  "gap":"none known"}]}`

const versionsJSON = `{"checked":"2026-12-21",
 "lines":[{"line":"4.14","java":"Java 8","plugin":"7.6.17","target":"default",
  "cites":[{"file":"PREREQS.md","contains":"Java 8"}]}],
 "differences":[{"since":"4.15","change":"new thing","action":"do it",
  "cites":[{"file":"PREREQS.md","contains":"since 4.15"}]}],
 "cves":[
  {"id":"CVE-2099-0001","summary":"one","checked":"2026-12-21","sources":["https://example.org/a"],
   "ranges":[{"line":"4.14","before":"4.14.2","fixed":"4.14.2"},{"line":"4.15","before":"4.15.1","fixed":"4.15.1"}]},
  {"id":"CVE-2099-0002","summary":"two","checked":"2026-12-21","sources":["https://example.org/b"],
   "ranges":[{"line":"4.13","before":"4.14.6","fixed":"","note":"no 4.13 fix is named"}]}]}`

// miniKit writes a repository with one kit that satisfies every rule, and returns the repository root.
func miniKit(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	put(t, repo, "build-n4-module-kit/templates/alpha/A.java", "class A {}\n")
	put(t, repo, "build-n4-module-kit/types/alpha.md", "# Type: alpha\nRun `toolbelt/lint-fail.sh`.\n"+
		"Run `toolbelt/lint-warn.sh`.\nRun `toolbelt/lint-kit.sh`.\n")
	put(t, repo, "build-n4-module-kit/PREREQS.md", "Java 8. New since 4.15.\n")
	put(t, repo, "build-n4-module-kit/toolbelt/lint-fail.sh", lintScript("lint-fail.sh", "1 FAIL", ""))
	put(t, repo, "build-n4-module-kit/toolbelt/lint-warn.sh", lintScript("lint-warn.sh", "1 WARN", ""))
	put(t, repo, "build-n4-module-kit/toolbelt/lint-kit.sh", lintScript("lint-kit.sh", "1 FAIL", "# Scope: kit\n"))
	put(t, repo, "build-n4-module-kit/matrices/module-types.json", modulesJSON)
	put(t, repo, "build-n4-module-kit/matrices/niagara-versions.json", versionsJSON)
	put(t, repo, "tests/a.bats", "")
	put(t, repo, "proof.md", "testng: 3 passed\n")
	return repo
}

func lintScript(name, exit, extra string) string {
	return "#!/usr/bin/env bash\n# " + name + " — checks a thing.\n# Usage: " + name + " <dir>\n# Exit: 0 clean, " +
		exit + "\n" + extra
}

func put(t *testing.T, repo, rel, text string) {
	t.Helper()
	path := filepath.Join(repo, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, repo, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func edit(t *testing.T, repo, rel, old, new string) {
	t.Helper()
	text := read(t, repo, rel)
	if !strings.Contains(text, old) {
		t.Fatalf("%s holds no %q", rel, old)
	}
	put(t, repo, rel, strings.Replace(text, old, new, 1))
}

// call runs the command on the kit of repo, with the given scaffold types.
func call(repo string, types []string, args ...string) (code int, out, errOut string) {
	var o, e bytes.Buffer
	s := cli.Stdio{Out: &o, Err: &e, Getenv: func(string) string { return "" }}
	code = run(append(args, filepath.Join(repo, "build-n4-module-kit")), s, types)
	return code, o.String(), e.String()
}

// The range of the longest matching line wins: "4" covers only the lines a CVE names no range for.
func TestCVELookupUsesTheMostSpecificLine(t *testing.T) {
	repo := miniKit(t)
	edit(t, repo, "build-n4-module-kit/matrices/niagara-versions.json", `"ranges":[{"line":"4.13"`,
		`"ranges":[{"line":"4","before":"4.14.6","note":"other lines"},{"line":"4.14","before":"4.14.2","fixed":"4.14.2"},{"line":"4.13"`)
	for version, want := range map[string]bool{"4.14.3.1": false, "4.14.1.1": true, "4.12.0.1": true} {
		_, out, _ := call(repo, []string{"alpha"}, "cve", version)
		if strings.Contains(out, "CVE-2099-0002") != want {
			t.Errorf("%s: want CVE-2099-0002 printed %v: %q", version, want, out)
		}
	}
}
