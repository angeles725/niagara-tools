package thirdparty

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
)

// stateRoots reads only the module ledger beside <module>-ux, never a workspace or kit ledger.
func stateRoots(rc string) []string {
	resolved, err := filepath.EvalSymlinks(rc)
	if err != nil {
		return nil
	}
	dir, err := filepath.Abs(resolved)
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
