package stubcompile

import (
	"path/filepath"
	"strings"
)

// sharedGroup is the template group that holds the shared modules (templates/kit-common: kitCommon, #1572). The
// scaffold emits one beside a module whose templates call it and wires api(project(":kitCommon-rt")), so the
// templates import it as a sibling source module, never as a jar.
const sharedGroup = "templates/kit-common"

// sharedSources lists the src directories of the shared modules' -rt parts (<group>/<module>/<module>-rt/src).
func sharedSources(root string) []string {
	dirs, _ := filepath.Glob(filepath.Join(root, kitDir, filepath.FromSlash(sharedGroup), "*", "*-rt", "src"))
	return dirs
}

// sharedFor is the extra source path of a template group: the shared modules' sources, for every group but the
// shared modules themselves (their own files are compiled as they are). Fixtures are standalone modules and get none.
func sharedFor(group string, shared []string) []string {
	if group == sharedGroup || !strings.HasPrefix(group, "templates/") {
		return nil
	}
	return shared
}
