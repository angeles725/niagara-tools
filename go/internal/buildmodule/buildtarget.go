package buildmodule

import (
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
)

// buildTargetsFile is the module root's list of build targets, one [name] block per Niagara install
// (buildstatefields.BuildTargetsFile): --target <name> names the block as well as the line of .deploy-targets.
const buildTargetsFile = buildstatefields.BuildTargetsFile

// loadBuildTarget reads the block --target names in <module-root>/.build-targets (#1486), once the module root is
// known: b.block is it, or nil when the module has no such file (the build is then as before). A file that does not
// read, or has no block of that name, is exit 10 naming it. A target that was never deployed has no line in
// .deploy-targets, so with a block --target and --first-deploy go together; without a file they exclude each other.
func (b *build) loadBuildTarget() int {
	name := b.opt.deployTarget
	if name == "" {
		return proceed
	}
	block, found, err := buildstatefields.ReadBuildTarget(b.root, name)
	switch {
	case err != nil:
		b.warn(msgBuildTarget, name, err)
		return ExitEnv
	case !found && b.opt.firstDeploy:
		b.warn(msgTargetExclusive)
		return ExitUsage
	case found:
		b.block = &block
	}
	return proceed
}

// blockLabel names the block in a message: "<file> [<target>]".
func (b *build) blockLabel() string {
	return filepath.Join(b.root, buildTargetsFile) + " [" + b.block.Name + "]"
}

// buildHome is niagara_home: the argument of the command line, else the block's, else $niagara_home.
func (b *build) buildHome() string {
	if b.block != nil && b.block.Home != "" && !b.opt.homeGiven {
		return b.block.Home
	}
	return b.opt.home
}

// buildJDK is the JDK 8: the block's, else $JAVA8, else the default one.
func (b *build) buildJDK() string {
	switch {
	case b.block != nil && b.block.JDK != "":
		return b.block.JDK
	case b.s.Env("JAVA8") != "":
		return b.s.Env("JAVA8")
	}
	return "/usr/lib/jvm/java-8-openjdk-amd64"
}

// recordSource says where each field of the Niagara record was read: a file, or a block of .build-targets.
type recordSource struct{ version, plugin string }

// niagaraRecord is the module's niagara_target and plugin_version: those of BUILD-STATE.md (stateRecord), each
// replaced by the field of the block when the block has it. A record that is not there is the zero Target.
func (b *build) niagaraRecord() (rec buildstatefields.Target, from recordSource, code int) {
	file, text, code := b.stateRecord()
	if code != proceed {
		return rec, from, code
	}
	if file != "" {
		var err error
		if rec, err = buildstatefields.ModuleTarget(text, b.opt.mod); err != nil {
			b.warn(msgSignerInvalid, err.Error(), file)
			return rec, from, ExitEnv
		}
		from = recordSource{file, file}
	}
	if b.block != nil && b.block.Version != "" {
		rec.Version, from.version = b.block.Version, b.blockLabel()
	}
	if b.block != nil && b.block.Plugin != "" {
		rec.Plugin, from.plugin = b.block.Plugin, b.blockLabel()
	}
	return rec, from, proceed
}

// recordLines words what each source set, one INFO line per file or block, the block first.
func (b *build) recordLines(rec buildstatefields.Target, from recordSource, version, plugin string) {
	type group struct{ fields, set []string }
	groups, order := map[string]*group{}, []string{}
	add := func(source, field, set string) {
		if groups[source] == nil {
			groups[source], order = &group{}, append(order, source)
		}
		groups[source].fields, groups[source].set = append(groups[source].fields, field), append(groups[source].set, set)
	}
	if version != "" {
		add(from.version, buildstatefields.TargetField+" "+rec.Version, "--target-version "+version)
	}
	if plugin != "" {
		add(from.plugin, buildstatefields.PluginField+" "+rec.Plugin, "--plugin-version "+plugin)
	}
	for _, source := range order {
		g := groups[source]
		b.say(msgNiagaraRecord, source, b.opt.mod, strings.Join(g.fields, ", "), strings.Join(g.set, ", "))
	}
}

// sayInstallPath ends a passing build of a target whose block names modules_dir with the install's modules path,
// the folder its jars are delivered to, so a loop over targets shows where each build goes (#1486). Nothing is
// delivered by the build; no block, or one with no modules_dir, prints nothing.
func (b *build) sayInstallPath() {
	if b.block != nil && b.block.ModulesDir != "" {
		b.say(msgInstallPath, b.block.ModulesDir)
	}
}
