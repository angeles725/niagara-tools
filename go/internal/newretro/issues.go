package newretro

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/retroissues"
)

// noIssuesFlag opts a run out of the hand-off to retro-issues. The usage line stays as the goldens recorded from the bash
// script pin it, so the flag is documented in the toolbelt/new-retro.sh header. The RETRO_ISSUES_NO_AUTO environment
// variable (any non-empty value) opts out of the filing itself, for every caller of retro-issues --auto.
const noIssuesFlag = "--no-issues"

// autoIssues hands the written retro to retro-issues --auto --if-filled (CONTRIBUTING.md § 6.3); a test swaps it.
var autoIssues cli.Main = retroissues.Main

// kitRootAndFlags is kitRoot after the value-less --no-issues flag is taken out of args (it may stand anywhere).
func kitRootAndFlags(args []string, s cli.Stdio) (root string, rest []string, noIssues bool) {
	var plain []string
	for _, a := range args {
		if a == noIssuesFlag {
			noIssues = true
		} else {
			plain = append(plain, a)
		}
	}
	root, rest = kitRoot(plain, s)
	return root, rest, noIssues
}

// writeAndFile writes the retro and, when it landed and issues are wanted, hands it to retro-issues.
func (r retro) writeAndFile(root string, s cli.Stdio, issues bool) int {
	code := r.write(root, s)
	if code == ExitOK && issues {
		r.fileIssues(root, s)
	}
	return code
}

// fileIssues runs retro-issues --auto --if-filled on the retro just written: a stub has no delta row to file and says
// nothing; a retro that holds rows is filed when gh and the denylist are there, and otherwise says what is missing. The
// retro is already written, so a failure here is a note on stderr and never changes the exit code.
func (r retro) fileIssues(root string, s cli.Stdio) {
	file := root + "/retros/" + r.date + "-" + r.slug + ".md"
	if code := autoIssues([]string{"--auto", "--if-filled", "--kit-root", root, file}, s); code != 0 {
		fmt.Fprintf(s.Err, "new-retro: the retro is written; retro-issues --auto exited %d: run retro-issues.sh --apply --write-back %s\n", code, file)
	}
}

// placeholderRow is row i of a fresh stub. Its delta cell is retroissues.PlaceholderDelta, the text the filer skips.
func placeholderRow(i int) string {
	return fmt.Sprintf("| Δ%d | %s | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n", i, retroissues.PlaceholderDelta)
}
