// Package migrationreadiness is lint-migration-readiness (issue #1574): the code of a module that will break when the
// Niagara release that leaves Java 8 arrives. The runtime is built for Java 8 SE compact3 VMs
// (niagara-help/devguide-clean/overview.txt:20 [CERT-doc]), the N4 permission layer is the Java Security Manager
// (niagara-help/guides-clean/AXtoN4Migration/rSecurityManagerChangesInN4_Programs.txt:7 [CERT-doc]), and a newer Java
// removes or closes what the code below uses. toolbelt/lint-migration-readiness.sh is the wrapper and its header is the
// user-facing contract; the guide is types/java-migration.md.
//
// A RootRule over the module root: every *.java (srcTest/ and a part's own test/ and build/ not entered) read as
// javasrc tokens, and every *.gradle, *.gradle.kts, pom.xml and build.xml read line by line. Seven categories, one
// WARN row each use, named at the start of its text: security-manager, jvm-internals, reflection, javaee-removed,
// thread-stop, finalizer and java8-flags. One ADVISORY summary row (check migration-summary) gives the count per
// category and a rough effort by the total: S up to 5 rows, M up to 25, L more. The rule is advisory: no row is a
// FAIL, and a clean module prints nothing.
//
// Limits: names only, no types are resolved (a Thread is known by a declaration in the same file; a non-public baja or
// tridium member by a literal in the file); a build setting made in a plugin or a version catalog is not seen.
package migrationreadiness

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-migration-readiness"

// Spec registers the rule: [--strict] [--] <module-root>, WARN rows (exit 1 under --strict), left out of n4lint --all.
func Spec() lint.Spec {
	return lint.Spec{
		Root:       rule{},
		Mode:       lint.One,
		ModuleRoot: true,
		Usage:      "usage: lint-migration-readiness.sh [--strict] <module-root>",
		EmptyError: lint.EmptyRow{Msg: "no *.java and no build file under the root (wrong path: pass the module root)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	skip     = []string{"srcTest", "node_modules"}
	javaSel  = lint.Selection{Names: []string{"*.java"}, Prune: skip, PrunePaths: lint.PartOutputs()}
	buildSel = lint.Selection{Names: []string{"*.gradle", "*.gradle.kts", "pom.xml", "build.xml"},
		Prune: skip, PrunePaths: lint.PartOutputs()}
)

// CheckRoot reads every Java and build file under root and reports the rows, then the summary.
func (rule) CheckRoot(root string) ([]lint.Finding, error) {
	jf, err := lint.Walk(root, javaSel)
	if err != nil {
		return nil, errors.New("cannot list every file under " + root + ": " + err.Error())
	}
	bf, err := lint.Walk(root, buildSel)
	if err != nil {
		return nil, errors.New("cannot list every file under " + root + ": " + err.Error())
	}
	if len(jf)+len(bf) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	var rows []found
	for _, p := range append(append([]string{}, jf...), bf...) {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, errors.New("cannot scan " + p + ": " + err.Error())
		}
		lines, _ := javasrc.Lines(bytes.NewReader(data))
		hits := scanBuild(lines)
		if strings.HasSuffix(p, ".java") {
			hits = scanJava(javasrc.NewFile(p, lines))
		}
		for _, h := range hits {
			rows = append(rows, found{p, h})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].path != rows[j].path {
			return rows[i].path < rows[j].path
		}
		return rows[i].line < rows[j].line
	})
	return report(root, rows), nil
}

// found is a hit in a file.
type found struct {
	path string
	hit
}

// report is the WARN row of each hit, then the summary row when there is one.
func report(root string, rows []found) []lint.Finding {
	if len(rows) == 0 {
		return nil
	}
	count := map[string]int{}
	out := make([]lint.Finding, 0, len(rows)+1)
	for _, r := range rows {
		count[r.cat]++
		out = append(out, lint.Finding{Path: r.path, Line: r.line, Msg: r.msg})
	}
	parts := make([]string, len(categories))
	for i, c := range categories {
		parts[i] = fmt.Sprintf("%s %d", c, count[c])
	}
	msg := fmt.Sprintf("findings %d: %s; effort %s (S up to 5 rows, M up to 25, L more)",
		len(rows), strings.Join(parts, ", "), effort(len(rows)))
	return append(out, lint.Finding{Check: "migration-summary", Severity: lint.Advisory, Path: root, Msg: msg})
}

// effort is the rough size of the work by the number of rows.
func effort(n int) string {
	switch {
	case n <= 5:
		return "S"
	case n <= 25:
		return "M"
	}
	return "L"
}
