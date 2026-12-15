package hookinstall

import (
	"fmt"
	"os"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/installtools"
)

// previousKey is the local config key --force records the core.hooksPath it replaced under; install-hooks
// --uninstall puts that value back. It is not in kitConfig: --check and --ensure do not expect it.
const previousKey = "n4kit.previous-hookspath"

// keepHook copies the hook --force is about to overwrite to <hook>.bak, or <hook>.bak.2, .bak.3... when an
// earlier backup is there: a backup is never written over. It is no hook name, so git never runs it.
func keepHook(hook string) (backup string, err error) {
	backup = hook + ".bak"
	for n := 2; ; n++ {
		if _, err := os.Lstat(backup); err != nil {
			break
		}
		backup = hook + ".bak." + strconv.Itoa(n)
	}
	return backup, installtools.Copy(hook, backup)
}

// recordHooksPath is what --force does with the core.hooksPath it replaces (current, not ours): it writes it
// to previousKey in the local config, and says so on stdout. It returns the status of a git config that failed
// (0 otherwise). A second --force finds our value in place and records nothing, so the first record stays.
func recordHooksPath(tool, dir, current string, s cli.Stdio) int {
	if current == "" || current == hooksDir {
		return 0
	}
	if _, status := installtools.GitStatus(dir, s.Err, "config", "--local", previousKey, current); status != 0 {
		return status
	}
	fmt.Fprintf(s.Out, "%s: the previous %s \"%s\" is recorded as %s in this repository's config\n",
		tool, hooksPathKey, current, previousKey)
	return 0
}

// restoreHooksPath is --uninstall after core.hooksPath was unset: the value --force recorded, if any, is set
// again and the record dropped; ok reports that it was. status is the exit status of a git command that failed.
func restoreHooksPath(dir string, s cli.Stdio) (previous string, ok bool, status int) {
	previous, err := installtools.GitConfig(dir, s.Err, installtools.Local, previousKey)
	if err != nil || previous == "" {
		return "", false, 0
	}
	if _, status := installtools.GitStatus(dir, s.Err, "config", "--local", hooksPathKey, previous); status != 0 {
		return previous, false, status
	}
	_, status = installtools.GitStatus(dir, s.Err, "config", "--local", "--unset", previousKey)
	return previous, status == 0, status
}
