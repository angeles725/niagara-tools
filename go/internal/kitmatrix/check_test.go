package kitmatrix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const modulesMD = "build-n4-module-kit/matrices/module-types.md"
const modulesData = "build-n4-module-kit/matrices/module-types.json"
const versionsData = "build-n4-module-kit/matrices/niagara-versions.json"

var alpha = []string{"alpha"}

// refused writes a good kit, applies break_, and requires `--check` and the write to exit 1 naming want,
// with no table written.
func refused(t *testing.T, types []string, want string, break_ func(repo string)) {
	t.Helper()
	repo := miniKit(t)
	break_(repo)
	for _, args := range [][]string{{"--check"}, nil} {
		code, _, errOut := call(repo, types, args...)
		if code != 1 || !strings.Contains(errOut, want) {
			t.Errorf("%v: exit %d, stderr %q; want exit 1 naming %q", args, code, errOut, want)
		}
	}
	if _, err := os.Stat(filepath.Join(repo, modulesMD)); err == nil {
		t.Error("a refused input wrote a table")
	}
}

func TestScaffoldTypeWithoutRow(t *testing.T) {
	refused(t, []string{"alpha", "beta"}, `scaffold type "beta" has no row`, func(string) {})
}

func TestRowForUnknownScaffoldType(t *testing.T) {
	refused(t, []string{}, `"alpha" is not a scaffold type`, func(string) {})
}

func TestRowNamesMissingFile(t *testing.T) {
	for _, c := range []struct{ old, missing string }{
		{`"templates/alpha"]`, "templates/gone"},
		{`"types/alpha.md"`, "types/gone.md"},
		{`"tests/a.bats"`, "tests/gone.bats"},
		{`"proof.md"`, "gone.md"},
	} {
		refused(t, alpha, c.missing+": no such file", func(repo string) {
			repl := `"` + c.missing + `"`
			if strings.HasSuffix(c.old, "]") {
				repl += "]"
			}
			edit(t, repo, modulesData, c.old, repl)
		})
	}
}

func TestTemplateDirectoryInNoRow(t *testing.T) {
	refused(t, alpha, "templates/orphan is in no row", func(repo string) {
		put(t, repo, "build-n4-module-kit/templates/orphan/x", "")
	})
}

func TestLiveProofNeedsARecord(t *testing.T) {
	refused(t, alpha, `proof.md does not contain "3 passed"`, func(repo string) {
		put(t, repo, "proof.md", "nothing ran\n")
	})
	refused(t, alpha, "a live proof needs file and contains", func(repo string) {
		edit(t, repo, modulesData, `"file":"proof.md","contains":"3 passed"`, `"file":"","contains":""`)
	})
}

func TestVersionFactNeedsItsCitation(t *testing.T) {
	refused(t, alpha, `PREREQS.md does not contain "since 4.15"`, func(repo string) {
		put(t, repo, "build-n4-module-kit/PREREQS.md", "Java 8 only.\n")
	})
	refused(t, alpha, "4.14: no citation", func(repo string) {
		edit(t, repo, versionsData, `"cites":[{"file":"PREREQS.md","contains":"Java 8"}]`, `"cites":[]`)
	})
}

func TestCVERowNeedsRangeSourceDateAndFix(t *testing.T) {
	for _, c := range []struct{ old, new, want string }{
		{`"before":"4.14.2"`, `"before":""`, "CVE-2099-0001: a range needs line and before"},
		{`"sources":["https://example.org/a"]`, `"sources":[]`, "CVE-2099-0001: no source URL"},
		{`"summary":"one","checked":"2026-12-21"`, `"summary":"one","checked":""`, "CVE-2099-0001: no date checked"},
		{`,"note":"no 4.13 fix is named"`, ``, "CVE-2099-0002: a range with no fixed version needs a note"},
	} {
		refused(t, alpha, c.want, func(repo string) { edit(t, repo, versionsData, c.old, c.new) })
	}
}
