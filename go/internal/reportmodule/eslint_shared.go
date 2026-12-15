package reportmodule

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// sharedESLint is the eslint that scripts/ci-local.sh installs once for every worktree of this machine:
// <cache>/niagara-tools/eslint/<sha256 of toolbelt/eslint/package-lock.json>/node_modules/.bin/eslint, <cache> being
// $XDG_CACHE_HOME or ~/.cache (scripts/lib/ci-local-js.sh keys the same directory). A new lock file is a new
// directory, so a worktree never runs an eslint its own lock file does not pin. "" when there is no such install.
func (r *report) sharedESLint() string {
	lock, err := os.ReadFile(r.x.tb + "/eslint/package-lock.json")
	if err != nil {
		return ""
	}
	cache := r.getenv("XDG_CACHE_HOME")
	if cache == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		cache = filepath.Join(home, ".cache")
	}
	key := fmt.Sprintf("%x", sha256.Sum256(lock))
	bin := filepath.Join(cache, "niagara-tools", "eslint", key, "node_modules", ".bin", "eslint")
	if isExec(bin) {
		return bin
	}
	return ""
}
