package launchergen

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/atomicfile"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Exit codes of launchergen (EXIT-CODES.md: usage 2, environment 3).
const (
	ExitOK    = 0 // launchers rewritten, or every listed launcher matches the table under --check
	ExitDrift = 1 // --check: a listed launcher's body differs from the table
	ExitUsage = 2 // a wrong command line; nothing written
	ExitEnv   = 3 // no table, a malformed table, an unreadable launcher or an unwritable one; nothing written
)

// DefaultRootEnv names the kit root used when no <kit-root> argument is given; toolbelt/gen-launchers.sh exports it.
const DefaultRootEnv = "LAUNCHERGEN_DEFAULT_ROOT"

const usage = "usage: launchergen [--check] [<kit-root>]  (default root: $" + DefaultRootEnv +
	", else build-n4-module-kit)\n"

// TablePath is the table, relative to the kit root.
const TablePath = "toolbelt/launchers.tsv"

// Main implements `launchergen [--check] [<kit-root>]`: it rewrites the body of every launcher listed in the table, or
// with --check writes nothing and names each launcher whose body differs from the table.
func Main(args []string, s cli.Stdio) int {
	check, root, given := false, s.Env(DefaultRootEnv), false
	if root == "" {
		root = "build-n4-module-kit"
	}
	for _, a := range args {
		switch {
		case a == "--check":
			check = true
		case a == "" || a[0] == '-' || given:
			fmt.Fprint(s.Err, usage)
			return ExitUsage
		default:
			root, given = a, true
		}
	}
	text, err := os.ReadFile(filepath.Join(root, TablePath))
	if err != nil {
		fmt.Fprintf(s.Err, "launchergen: %v\n", err)
		return ExitEnv
	}
	rows, err := ParseTable(string(text))
	if err != nil {
		fmt.Fprintf(s.Err, "launchergen: %s: %v\n", TablePath, err)
		return ExitEnv
	}
	var drifted []string
	var want []string // the new text of drifted[i]
	for _, r := range rows {
		rel := "toolbelt/" + r.Name + ".sh"
		got, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			fmt.Fprintf(s.Err, "launchergen: %v\n", err)
			return ExitEnv
		}
		next, err := Rewrite(string(got), r)
		if err != nil {
			fmt.Fprintf(s.Err, "launchergen: %s: %v\n", rel, err)
			return ExitEnv
		}
		if next != string(got) {
			drifted, want = append(drifted, rel), append(want, next)
		}
	}
	if check {
		return report(s, rows, drifted)
	}
	for i, rel := range drifted {
		if err := atomicfile.Write(filepath.Join(root, rel), []byte(want[i])); err != nil {
			fmt.Fprintf(s.Err, "launchergen: cannot write %s: %v\n", rel, err)
			return ExitEnv
		}
	}
	fmt.Fprintf(s.Out, "launchergen: rewrote %d of %d launchers under %s/toolbelt\n", len(drifted), len(rows), root)
	return ExitOK
}

// report is --check's verdict: one stderr line per drifted launcher and the fix, or one stdout line when none.
func report(s cli.Stdio, rows []Row, drifted []string) int {
	if len(drifted) == 0 {
		fmt.Fprintf(s.Out, "launchergen: the %d listed launchers match %s\n", len(rows), TablePath)
		return ExitOK
	}
	for _, rel := range drifted {
		fmt.Fprintf(s.Err, "launchergen: %s differs from the table\n", rel)
	}
	fmt.Fprintf(s.Err, "launchergen: %d launcher(s) out of date; "+
		"regenerate: bash build-n4-module-kit/toolbelt/gen-launchers.sh\n", len(drifted))
	return ExitDrift
}
