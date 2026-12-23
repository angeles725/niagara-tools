package kitmatrix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckFailsUntilTheTablesAreWritten(t *testing.T) {
	repo := miniKit(t)
	if code, _, errOut := call(repo, alpha, "--check"); code != 1 || !strings.Contains(errOut, "module-types.md is stale") {
		t.Fatalf("no table: exit %d, stderr %q", code, errOut)
	}
	if code, _, errOut := call(repo, alpha); code != 0 {
		t.Fatalf("write: exit %d, stderr %q", code, errOut)
	}
	if code, _, errOut := call(repo, alpha, "--check"); code != 0 {
		t.Fatalf("fresh: exit %d, stderr %q", code, errOut)
	}
	for _, c := range []struct{ data, old, new, table string }{
		{modulesData, "none known", "a new gap", "module-types.md"},
		{versionsData, "new thing", "newer thing", "niagara-versions.md"},
	} {
		edit(t, repo, c.data, c.old, c.new)
		if code, _, errOut := call(repo, alpha, "--check"); code != 1 || !strings.Contains(errOut, c.table+" is stale") {
			t.Errorf("edited %s: exit %d, stderr %q", c.data, code, errOut)
		}
		edit(t, repo, c.data, c.new, c.old)
	}
}

func TestTablesHoldTheRows(t *testing.T) {
	repo := miniKit(t)
	if code, _, errOut := call(repo, alpha); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	modules := read(t, repo, modulesMD)
	for _, want := range []string{"| alpha | `alpha` |", "[alpha](../types/alpha.md)", "live: station test ([record](../../proof.md))",
		"none known"} {
		if !strings.Contains(modules, want) {
			t.Errorf("module table lacks %q:\n%s", want, modules)
		}
	}
	versions := read(t, repo, "build-n4-module-kit/matrices/niagara-versions.md")
	for _, want := range []string{"| 4.14 | Java 8 | 7.6.17 | default |", "| 4.15 | new thing | do it |",
		"| CVE-2099-0001 |", "4.15 before 4.15.1: fixed 4.15.1", "no 4.13 fix is named", "https://example.org/a", "2026-12-21"} {
		if !strings.Contains(versions, want) {
			t.Errorf("version table lacks %q:\n%s", want, versions)
		}
	}
}

func TestLintsAreTheFailingModuleLintsTheGuidesName(t *testing.T) {
	repo := miniKit(t)
	call(repo, alpha)
	b, _ := os.ReadFile(filepath.Join(repo, modulesMD))
	table := string(b)
	if !strings.Contains(table, "`lint-fail`") || strings.Contains(table, "lint-warn") || strings.Contains(table, "lint-kit`") {
		t.Errorf("lint column wrong:\n%s", table)
	}
}

func TestCVELookup(t *testing.T) {
	const notSafe = "no match is not proof of safety"
	repo := miniKit(t)
	for _, c := range []struct {
		version  string
		code     int
		has, not []string
	}{
		{"4.14.0.162", 0, []string{"CVE-2099-0001", "4.14.2", "https://example.org/a", "2026-12-21"}, []string{"0002"}},
		{"4.14.2", 1, []string{"no row applies to 4.14.2"}, []string{"CVE-"}},
		{"4.14.10.1", 1, nil, []string{"CVE-"}},
		{"4.15.0.20", 0, []string{"CVE-2099-0001", "4.15.1"}, nil},
		{"4.13.2.18", 0, []string{"CVE-2099-0002", "no 4.13 fix is named"}, []string{"0001"}},
		{"5.0.0", 1, []string{"no row covers 5.0.0"}, []string{"CVE-"}},
	} {
		code, out, errOut := call(repo, alpha, "cve", c.version)
		if code != c.code || !strings.Contains(out, notSafe) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", c.version, code, out, errOut)
		}
		for _, w := range c.has {
			if !strings.Contains(out, w) {
				t.Errorf("%s: stdout lacks %q: %q", c.version, w, out)
			}
		}
		for _, w := range c.not {
			if strings.Contains(out, w) {
				t.Errorf("%s: stdout holds %q: %q", c.version, w, out)
			}
		}
	}
}

func TestUsage(t *testing.T) {
	repo := miniKit(t)
	for _, args := range [][]string{{"cve", "4.14"}, {"cve", "4.14.x"}, {"cve"}, {"--bogus"}} {
		code, out, errOut := call(repo, alpha, args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "usage: kit-matrix") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
	code, out, _ := call(repo, alpha, "--help")
	if code != 0 || !strings.Contains(out, "kit-matrix cve <version>") || !strings.Contains(out, "exit:") {
		t.Errorf("help: exit %d, stdout %q", code, out)
	}
	if code, _, errOut := call(t.TempDir(), alpha, "--check"); code != 3 || errOut == "" {
		t.Errorf("no matrices: exit %d, stderr %q", code, errOut)
	}
}
