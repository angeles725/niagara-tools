package scaffoldmodule

import "github.com/angeles725/niagara-tools/go/internal/fsutil"

// kitCommonOverlay adds templates/kit-common to a gradle group whose module ships templates that call the shared cores
// (the dashboard's login and the service's export sample, issue #1572). The kitCommon module root is emitted beside the
// module's own root (<out>/<Module>/kitCommon, a library module with its own MODULE-MAP.md: the strict structure
// rules judge each root alone) and the module's -rt gradle file gains api(project(":kitCommon-rt")); the plugin
// writes the module.xml dependency from it, with the floor of the group's defaultModuleVersion. The cores are the
// vendor's copy (com.<vendor>.kitCommon.model), so the group builds without anything outside it.
func kitCommonOverlay(toolbelt, dest string, n names, typ moduleType) *failure {
	if !usesKitCommon(typ) {
		return nil
	}
	root := toolbelt + "/../" + kitCommonDir
	if !fsutil.IsFile(root + "/" + kitCommonProbe) {
		return failf(ExitEnv, kitCommonMissing, root)
	}
	rules, to := n.loginTextRules(), dest+"/"+kitCommonModule
	if err := copyTree(root+"/"+kitCommonModule, to, n.loginPathRules(), rules, rewriteAll, nil); err != nil {
		return failf(ExitEnv, writeFault, err)
	}
	return kitCommonDependency.apply(root, dest+"/"+n.module, n, rules)
}

// usesKitCommon says which runs carry the module: the ones whose tree has templates/dashboard-login or
// templates/service-job (the minimal service calls no core, so it has no dependency).
func usesKitCommon(typ moduleType) bool {
	return typ.ownLogin || typ.overlay == "service-job"
}

const (
	kitCommonDir     = "templates/kit-common"
	kitCommonProbe   = "fragments/gradle-deps.txt" // the file whose presence says the template is bundled
	kitCommonModule  = "kitCommon"
	kitCommonMissing = "scaffold-module: the kit-common template is missing: %s\n"
)

// kitCommonDependency is the fragment of templates/kit-common/fragments; its file is relative to <Module>/<Module>.
var kitCommonDependency = edit{file: "ModuleA-rt/ModuleA-rt.gradle.kts", anchor: "  api(\":baja\")\n",
	fragment: "gradle-deps.txt", after: true, name: "kit-common dependency"}
