package structure

import (
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

func TestSigningSelector(t *testing.T) {
	const missing = "applies com.tridium.niagara-signing without (uncommented) allowDefaultProfile.set(false) (or = false), niagaraSigning {, aliases, signingProfileFile" +
		" — add signingServices { signingProfileFactory { allowDefaultProfile.set(false) } } + niagaraSigning { aliases; signingProfileFile } (templates/signing-root.gradle.kts)\n"
	const unchecked = "could not scan the root for the signing block (line 2: unterminated string) — signing block unchecked\n"
	for _, tt := range []struct {
		name, signer, build string
		code                int
		severity, reason    string
	}{
		{"recorded signer", "CodeSigning", ktsSign, 1, "FAIL", missing},
		{"unknown signer", "unknown", ktsSign, 0, "WARN", missing},
		{"unchecked script", "CodeSigning", ktsSign + "val x = \"open\n", 0, "WARN", unchecked},
		{"complete block", "CodeSigning", ktsSign + ktsBlock, 0, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			// L5 fails and L14 cannot scan. Neither may affect the selected check.
			testutil.WriteTree(t, dir, map[string]string{
				".git/HEAD":                 "x\n",
				"settings.gradle.kts":       "/* open\n",
				"build.gradle.kts":          tt.build,
				"M/A-rt/module-include.xml": "<types/>\n",
				"M/BUILD-STATE.md":          "<!-- build-state.v1 -->\nexpected_signer: " + tt.signer + "\n<!-- /build-state.v1 -->\n",
			})
			var want string
			if tt.severity != "" {
				want = tt.severity + "  L15  " + dir + "/build.gradle.kts  " + tt.reason
			}
			if code, out, stderr := run("--rule", "L15", filepath.Join(dir, "M")); code != tt.code || out != want || stderr != "" {
				t.Errorf("got (%d, %q, %q), want (%d, %q, empty)", code, out, stderr, tt.code, want)
			}
		})
	}
}

func TestSigningSelectorArguments(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "M")
	state := "<!-- build-state.v1 -->\nexpected_signer: CodeSigning\n<!-- /build-state.v1 -->\n"
	files := map[string]string{".git/HEAD": "x\n", "M/BUILD-STATE.md": state, "M/A-rt/module-include.xml": "<types/>\n"}
	testutil.WriteTree(t, dir, files)
	const usage = "usage: lint-structure.sh --rule L15 <module-root>\n"
	for _, tt := range []struct {
		name     string
		args     []string
		code     int
		out, err string
	}{
		{"missing value", []string{"--rule"}, 3, "", usage},
		{"missing root", []string{"--rule", "L15"}, 3, "", usage},
		{"unknown rule", []string{"--rule", "L16", root}, 3, "", usage},
		{"empty rule", []string{"--rule", "", root}, 3, "", usage},
		{"repeated selector", []string{"--rule", "L15", "--rule", "L15", root}, 3, "", usage},
		{"extra root", []string{"--rule", "L15", root, dir}, 3, "", usage},
		{"bad root", []string{"--rule", "L15", root + "/absent"}, 3, "", "lint-structure: not a directory: " + root + "/absent\n"},
		{"no profiles", []string{"--rule", "L15", dir}, 3, "ERROR  lint-structure  " + dir + "  no module profiles found (no *-rt/-ux/-wb/-se/-doc or build-file sub-directory: wrong path or not a module root)\n", ""},
		{"raw refuses later args", []string{root, "--rule", "L15"}, 3, "", "lint-structure: unexpected argument: --rule\nusage: lint-structure.sh <module-root>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if code, out, stderr := run(tt.args...); code != tt.code || out != tt.out || stderr != tt.err {
				t.Errorf("got (%d, %q, %q), want (%d, %q, %q)", code, out, stderr, tt.code, tt.out, tt.err)
			}
			for path, want := range files {
				if got := testutil.ReadFile(t, filepath.Join(dir, path)); got != want {
					t.Errorf("%s changed: got %q, want %q", path, got, want)
				}
			}
		})
	}
}
