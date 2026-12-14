package ngdeploy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
)

// applyBuildTarget is the phase after the env file: with --target <name> (or DEPLOY_TARGET) and a
// <module root>/.build-targets file, the block of that name sets NIAGARA_HOME, NIAGARA_USER_HOME, JAVA_HOME and
// STATION_MODULES_DIR from its niagara_home, niagara_user_home, jdk and modules_dir, whatever the env file or the
// environment holds (the one name names the station, so the install paths follow it); a key the block lacks stays
// as it is. Its plugin_version is handed to gradle as --plugin-version is (another --plugin-version is exit 10), and
// its niagara_target is the record checkRecordedTarget holds the station to. One line says what the block set.
// An unknown target or a file that does not read is exit 10. No file, no name, or a name that is not a target
// name (checkTarget refuses it) change nothing. [ev: issue #1486]
func (d *deploy) applyBuildTarget() int {
	name := d.raw[optTarget]
	if name == "" || !targetName.MatchString(name) || d.env("GRADLEW_PATH") == "" { // checkSettings reports a missing GRADLEW_PATH
		return proceed
	}
	block, found, err := buildstatefields.ReadBuildTarget(d.moduleRoot(), name)
	switch {
	case err != nil:
		return d.fail(ExitEnv, msgBuildTarget, name, err)
	case !found:
		return proceed
	}
	d.block = &block
	var set []string
	for _, s := range []struct{ key, value string }{{"NIAGARA_HOME", block.Home}, {"NIAGARA_USER_HOME", block.UserHome},
		{"JAVA_HOME", block.JDK}, {"STATION_MODULES_DIR", block.ModulesDir}} {
		if s.value != "" {
			d.fileEnv[s.key] = s.value
			os.Setenv(s.key, s.value)
			set = append(set, s.key+"="+s.value)
		}
	}
	if block.Plugin != "" {
		if code := d.blockPlugin(block); code != proceed {
			return code
		}
		set = append(set, "plugin_version="+block.Plugin)
	}
	if block.Version != "" {
		set = append(set, "niagara_target="+block.Version)
	}
	if block.Signer != "" {
		set = append(set, "expected_signer="+block.Signer)
	}
	if len(set) == 0 {
		set = []string{"no setting"}
	}
	d.say(noteBuildTarget, name, d.blockFile(), strings.Join(set, ", "))
	return proceed
}

// blockPlugin hands the plugin_version of the block to gradle, unless --plugin-version gave the same one.
func (d *deploy) blockPlugin(block buildstatefields.BuildTarget) int {
	prop := "-PniagaraPluginVersion=" + block.Plugin
	for _, given := range d.gradleProps {
		if value, ok := strings.CutPrefix(given, "-PniagaraPluginVersion="); ok && value != block.Plugin {
			return d.fail(ExitEnv, msgBlockPlugin, value, block.Plugin, block.Name, d.blockFile())
		} else if ok {
			return proceed
		}
	}
	d.gradleProps = append(d.gradleProps, prop)
	return proceed
}

// blockFile is the .build-targets file of the module root.
func (d *deploy) blockFile() string {
	return filepath.Join(d.moduleRoot(), buildstatefields.BuildTargetsFile)
}

// blockLabel names the block in a message: "<file> [<target>]".
func (d *deploy) blockLabel() string { return fmt.Sprintf("%s [%s]", d.blockFile(), d.block.Name) }
