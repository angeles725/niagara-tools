package kitticket

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// TestSlugMultiLine pins the slug of titles a golden case cannot spell (its args are one per line); each want
// is what the bash pipeline printed for that title under LC_ALL=C.
func TestSlugMultiLine(t *testing.T) {
	for title, want := range map[string]string{
		"ab\ncdefg":  "ab\ncdefg",
		"Fix it\n":   "fix-it",
		"\n\nabc":    "\n\nabc-ticket",
		"abcdef\n\n": "abcdef",
		"-x-\n-y-":   "x\ny-ticket",
		"ABC\tDEF":   "abc-def",
	} {
		if got := slug(title); got != want {
			t.Errorf("slug(%q) = %q, want %q", title, got, want)
		}
	}
}

// TestSplitGlob pins the unquoted-$REPO_FLAG expansion beyond the goldens: hidden entries need a dot pattern,
// [!x] negates, a malformed pattern stays literal.
func TestSplitGlob(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, f := range []string{"ga", "gb", ".gc", "hx"} {
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for in, want := range map[string][]string{
		"--repo g*":      {"--repo", "ga", "gb"},
		"--repo .g*":     {"--repo", ".gc"},
		"--repo g[!a]":   {"--repo", "gb"},
		"--repo [":       {"--repo", "["},
		"--repo \ta\nb ": {"--repo", "a", "b"},
	} {
		if got := splitGlob(in); !slices.Equal(got, want) {
			t.Errorf("splitGlob(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestAnOptionInsteadOfATitleNeverReachesGh: --help once opened a public issue titled "--help" (#1755).
func TestAnOptionInsteadOfATitleNeverReachesGh(t *testing.T) {
	bin, kit := t.TempDir(), t.TempDir()
	called := filepath.Join(bin, "called")
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\n: > '"+called+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := func(k string) string { return map[string]string{"PATH": bin, "KIT": kit}[k] }
	for arg, want := range map[string]int{"--help": 0, "-h": 0, "--from": 2, "-x": 2} {
		var out, errOut bytes.Buffer
		code := Command(Host{Today: func() string { return "2026-01-02" }, Pid: 1, Env: []string{"PATH=" + bin}, Stdin: &bytes.Buffer{}})(
			[]string{arg}, cli.Stdio{Out: &out, Err: &errOut, Getenv: env})
		if code != want {
			t.Errorf("%s: exit %d, want %d (%s)", arg, code, want, errOut.String())
		}
		if _, err := os.Stat(called); err == nil {
			t.Fatalf("%s ran gh", arg)
		}
		if held, _ := os.ReadDir(kit); len(held) != 0 {
			t.Errorf("%s wrote %v", arg, held)
		}
	}
}
