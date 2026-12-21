package structure

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/modulemap"
	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

func emptyPartTree(decl string, extra map[string]string) map[string]string {
	tree := map[string]string{".git/HEAD": "x\n",
		"M/MODULE-MAP.md": "# MODULE-MAP\n\nmodularity: strict\n" + decl + "\n" + mapTable +
			"| plumbing | ux | M-ux/M-ux.gradle.kts; M-ux/module-include.xml | — | build only |\n",
		"M/M-ux/M-ux.gradle.kts":    "",
		"M/M-ux/module-include.xml": "<types/>\n"}
	for k, v := range extra {
		tree[k] = v
	}
	return tree
}

// TestDeclaredEmptyPart (#1744): a declared empty part gets an INFO row quoting the reason in place of the L9
// FAIL; a refused declaration (no reason, unknown profile) keeps it and FAILs the map line; a stale one WARNs.
func TestDeclaredEmptyPart(t *testing.T) {
	const why = "kept for dependents"
	wb := map[string]string{"M/M-wb/module-include.xml": "<types/>\n"}
	for _, tc := range []struct {
		name, decl  string
		extra       map[string]string
		code        int
		has, hasNot []string
	}{
		{"declared", "empty-part: ux — " + why, nil, 0,
			[]string{"M-ux  L9: declared empty part (MODULE-MAP.md:4 empty-part: ux): " + why, "INFO  lint-structure  "},
			[]string{"FAIL", "WARN"}},
		{"that part only", "empty-part: ux — " + why, wb, 1,
			[]string{"INFO  lint-structure", "M-wb  " + l9Empty + ")"}, []string{"M-ux  " + l9Empty}},
		{"no reason", "empty-part: ux — ", nil, 1,
			[]string{"MODULE-MAP.md:4  L9: empty-part refused: no reason (want empty-part: <profile> — <reason>)", "M-ux  " + l9Empty},
			[]string{"INFO"}},
		{"unknown profile", "empty-part: web — " + why, nil, 1,
			[]string{"MODULE-MAP.md:4  L9: empty-part refused: unknown profile \"web\" (want rt, ux, wb, se or doc)", "M-ux  " + l9Empty},
			[]string{"INFO"}},
		{"stale: rc file", "empty-part: ux — " + why, map[string]string{"M/M-ux/src/rc/a.js": "x\n"}, 1,
			[]string{"M-ux  " + l9Empty, "L9: stale declaration (MODULE-MAP.md:4 empty-part: ux): the part holds 0 classes, 1 rc file, 0 types; remove the empty-part line"},
			[]string{"INFO"}},
		{"stale: class", "empty-part: ux — " + why, map[string]string{"M/M-ux/src/com/v/M/model/B.java": "package com.v.M.model;\n",
			"M/M-ux/srcTest/test/com/v/M/model/BTest.java": "package com.v.M.model;\n"}, 0,
			[]string{"WARN  lint-structure", "the part holds 1 class, 0 rc files, 0 types"}, []string{"INFO", "FAIL"}},
		{"stale: type", "empty-part: ux — " + why, map[string]string{"M/M-ux/module-include.xml": "<types>\n<type name=\"A\" class=\"a.B\"/>\n</types>\n",
			"M/M-ux/module.lexicon": "a=b\n"}, 1,
			[]string{"M-ux  " + l9Empty, "the part holds 0 classes, 0 rc files, 1 type;"}, []string{"INFO"}},
	} {
		dir := t.TempDir()
		testutil.WriteTree(t, dir, emptyPartTree(tc.decl, tc.extra))
		code, out, errs := run(filepath.Join(dir, "M"))
		if code != tc.code || errs != "" {
			t.Errorf("%s: exit %d (want %d), stderr %q\n%s", tc.name, code, tc.code, errs, out)
		}
		for _, s := range tc.has {
			if !strings.Contains(out, s) {
				t.Errorf("%s: missing %q in:\n%s", tc.name, s, out)
			}
		}
		for _, s := range tc.hasNot {
			if strings.Contains(out, s) {
				t.Errorf("%s: unwanted %q in:\n%s", tc.name, s, out)
			}
		}
	}
}

// TestDeclaredEmptyPartMapPassesModuleMap: the declaration is a header line lint-module-map ignores.
func TestDeclaredEmptyPartMapPassesModuleMap(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTree(t, dir, emptyPartTree("empty-part: ux — kept", nil))
	rows, err := modulemap.Spec().Root.(lint.RootRule).CheckRoot(filepath.Join(dir, "M"))
	if err != nil || len(rows) != 0 {
		t.Errorf("lint-module-map: %v %v", rows, err)
	}
}
