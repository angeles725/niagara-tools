package puretest

import (
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// kitCommonRoot is the module root of the shared cores the scaffold emits beside a dashboard or service module's
// own root, in the same gradle group (templates/kit-common): <group>/kitCommon/kitCommon-rt.
const (
	kitCommonModule = "kitCommon"
	kitCommonPart   = "kitCommon-rt"
	// kitCommonTemplate is the kit's own templates/kit-common, a sibling of the other templates.
	kitCommonTemplate = "kit-common"
)

// kitCommonSources is the src/ of <group>/kitCommon/kitCommon-rt for a part dir <group>/<Module>/<Module>-rt, "" when
// the group holds no such module (a module that does not use kit-common) or when the part dir is kitCommon-rt itself,
// whose src/ is already on the path. A pure test of an adapter that calls a kit-common core compiles only with it on
// the source path. A kit template that is itself the part dir (templates/ws-placement) gets the sibling template's
// templates/kit-common/kitCommon/kitCommon-rt/src, where the kit keeps its one copy of the shared cores (#1548).
func kitCommonSources(part string) string {
	moduleDir, base := filepath.Split(filepath.Clean(part))
	if base == kitCommonPart {
		return ""
	}
	group := filepath.Dir(filepath.Clean(moduleDir))
	if src := filepath.Join(group, kitCommonModule, kitCommonPart, mainSources); lint.IsDir(src) {
		return src
	}
	if src := filepath.Join(moduleDir, kitCommonTemplate, kitCommonModule, kitCommonPart, mainSources); lint.IsDir(src) {
		return src
	}
	return ""
}
