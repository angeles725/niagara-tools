package thirdparty

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
)

// stateRoots reads only the module ledger beside <module>-ux, never a workspace or kit ledger.
func stateRoots(rc string) []string {
	// Include the logical working directory in link resolution. Joining or cleaning
	// the input first would collapse a link followed by .. before following it.
	if !filepath.IsAbs(rc) {
		cwd, err := os.Getwd()
		if err != nil {
			return nil
		}
		rc = cwd + string(filepath.Separator) + rc
	}
	dir, err := filepath.EvalSymlinks(rc)
	if err != nil || filepath.Base(dir) != "rc" || filepath.Base(filepath.Dir(dir)) != "src" {
		return nil
	}
	artifact := filepath.Dir(filepath.Dir(dir))
	module, ok := strings.CutSuffix(filepath.Base(artifact), "-ux")
	if !ok || module == "" {
		return nil
	}
	file := filepath.Join(filepath.Dir(artifact), "BUILD-STATE.md")
	if info, err := os.Lstat(file); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var roots []string
	for _, entry := range buildstatefields.ModuleVendoredRoots(string(data), module) {
		// Permit one trailing slash, but never normalize dot segments or repeated slashes.
		rel, ok := cleanRoot(entry)
		if ok && rel == strings.TrimSuffix(entry, "/") && realRoot(dir, rel) {
			roots = append(roots, rel)
		}
	}
	return roots
}

// realRoot checks every component: Lstat on the final directory alone follows parent links.
func realRoot(dir, rel string) bool {
	for part := range strings.SplitSeq(rel, "/") {
		dir = filepath.Join(dir, part)
		if !isDir(dir) {
			return false
		}
	}
	return true
}
