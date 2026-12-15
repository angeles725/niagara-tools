package scaffoldmodule

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// typeOverlay lays templates/<overlay> over the fixture copy of a type that has one (the service, the worker,
// the third-party library): the
// template's files sit below <Module>/<Module> (the module directory, the one MODULE-MAP.md is in), carry the
// template tokens and replace a fixture file of the same path, so the library fixture's plumbing (its
// -rt gradle file, module-include.xml, `type: library` map) becomes the type's own.
func typeOverlay(toolbelt, dest string, n names, typ moduleType) *failure {
	if typ.overlay == "" {
		return nil
	}
	root := toolbelt + "/../templates/" + typ.overlay
	if !fsutil.IsFile(root + "/" + overlayProbe) {
		name, _, _ := strings.Cut(typ.overlay, "/") // "rpc-endpoint/files": the template is the directory above files/
		return failf(ExitEnv, overlayMissing, name, root)
	}
	base := dest + "/" + n.module
	if err := copyTree(root, base, n.loginPathRules(), n.loginTextRules(), rewriteAll, nil); err != nil {
		return failf(ExitEnv, writeFault, err)
	}
	return nil
}
