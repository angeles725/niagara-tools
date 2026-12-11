package reportmodule

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/servlet"
)

// declaresServlet reports whether a *.java under src has a class header extending BWebServlet, read as
// lint-servlet reads it (comments and literals blanked, `extends` and the base name on one line or several).
// lint-servlet prints no row for a servlet with nothing to report, so a clean servlet and a module with none
// look alike in its output; this tells them apart (retro wymx-planta3-module Δ3). The walk prunes what the lint
// prunes: dot-directories and *-worktrees. A file that cannot be read is skipped.
func declaresServlet(src string) bool {
	found := false
	_ = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			if n := d.Name(); p != src && (strings.HasPrefix(n, ".") || strings.HasSuffix(n, "-worktrees")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".java") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		raw, err := javasrc.Lines(strings.NewReader(string(b)))
		if err != nil {
			return nil
		}
		code, _ := javasrc.BlankLiterals(javasrc.NewFile(p, raw).Stripped(), nil)
		found = servlet.Declared(code)
		return nil
	})
	return found
}
