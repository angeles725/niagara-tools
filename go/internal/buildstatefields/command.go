package buildstatefields

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
)

// Exit codes of sweep-build-state (unchanged from the bash tool).
const (
	ExitOK    = 0 // clean (the --age report always exits 0)
	ExitFail  = 1 // a named integrity violation
	ExitUsage = 2 // usage: a wrong argument count, a missing --today, a --today or --max-age that is not valid
	ExitEnv   = 3 // environment error: a missing or unreadable file or directory
)

// Main implements `sweep-build-state <BUILD-STATE.md> <retros-dir> <INDEX.md>` (the content check)
// and `sweep-build-state --age --today <YYYY-MM-DD> [--max-age N] <retros-dir> <INDEX.md>` (the
// retro-debt aging report).
func Main(args []string, s cli.Stdio) int {
	if len(args) > 0 && args[0] == "--age" {
		return age(args[1:], s)
	}
	if len(args) != 3 {
		fmt.Fprint(s.Err, usageText)
		return ExitUsage
	}
	state, retrodir, index := args[0], args[1], args[2]
	switch {
	case !gen.IsRegular(state):
		fmt.Fprintf(s.Err, "sweep: no BUILD-STATE file: %s\n", state)
		return ExitEnv
	case !gen.IsDir(retrodir):
		fmt.Fprintf(s.Err, "sweep: no retros dir: %s\n", retrodir)
		return ExitEnv
	case !gen.IsRegular(index):
		fmt.Fprintf(s.Err, "sweep: no INDEX file: %s\n", index)
		return ExitEnv
	}
	if msg, code := content(state, retrodir, index, s); code != ExitOK {
		if msg != "" {
			fmt.Fprintf(s.Err, "sweep: %s\n", msg)
		}
		return code
	}
	return ExitOK
}

// content runs the checks in order (envelopes, INDEX, ledger evidence tags, freshness) and returns the first
// failure; module-field WARNs go to stderr and never change the exit.
func content(state, retrodir, index string, s cli.Stdio) (string, int) {
	// 1. envelope well-formedness
	text, err := os.ReadFile(state)
	if err != nil {
		return fmt.Sprintf("cannot read BUILD-STATE file: %s: %v", state, err), ExitEnv
	}
	if msg := CheckState(string(text)); msg != "" {
		return msg, ExitFail
	}
	for _, w := range EnvelopeWarnings(string(text)) {
		fmt.Fprintf(s.Err, "sweep: WARN %s\n", w) // a WARN never changes the exit
	}

	// 2. INDEX integrity
	indexText, err := os.ReadFile(index)
	if err != nil {
		return fmt.Sprintf("cannot read INDEX file: %s: %v", index, err), ExitEnv
	}
	rows, msg, code := indexRows(string(indexText), retrodir, s)
	if code != ExitOK {
		return msg, code
	}
	if msg, code := unindexedRetro(retrodir, rows); code != ExitOK {
		return msg, code
	}
	// 3. evidence tags of the ledger fragments. The kit root is the retros directory's parent: every kit lays out
	// <kit>/retros and <kit>/ledger.d side by side (gen-build-state reads ledger.d from the same root); a retrodir
	// elsewhere has no ledger.d beside it, and ledgerTags then has nothing to check.
	if msg, code := ledgerTags(abs(retrodir + "/..")); code != ExitOK {
		return msg, code
	}
	return freshness(state, retrodir, index, string(indexText), s)
}

// abs is the logical absolute path, as `cd <dir> && pwd` printed it (no symlink resolution).
func abs(path string) string {
	a, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return a
}
