package buildmodule

import (
	"strings"
	"testing"
)

// The tests of .build-targets (#1486): --target <name> names a block of <module root>/.build-targets as well as
// the line of .deploy-targets, and the block sets what the positional niagara_home, $JAVA8 and the module's
// BUILD-STATE record set otherwise.

// installAt makes a second Niagara home, an installation of version, and returns it.
func (f *fixture) installAt(name, version string) string {
	f.t.Helper()
	home := f.dir + "/" + name
	f.mkdir(home + "/" + m2Repository + "/" + modulePluginDir + "/7.6.22")
	f.jar(home+"/modules/baja.jar", version, "")
	return home
}

// targets writes the module's .build-targets file and returns its path.
func (f *fixture) targets(text string) string {
	f.t.Helper()
	f.write(f.root+"/"+buildTargetsFile, text)
	return f.root + "/" + buildTargetsFile
}

// buildTarget runs the chain on the module with --target and no niagara_home argument.
func (f *fixture) buildTarget(name string, flags ...string) int {
	f.t.Helper()
	flags = append([]string{"--install-into-home", "--first-deploy", "--target", name, "--no-drift-check", "--no-report"}, flags...)
	return f.run(append(flags, f.root, "Foo")...)
}

// Rule: a block sets the home, the JDK, the target version and the plugin of the build, none of them given on the
// command line, and one INFO line names the file and the block.
func TestABuildTargetBlockSetsTheBuild(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.homeIs("4.14.0.162")
	f.mkdir(f.dir + "/jdk8b")
	path := f.targets("[v414]\nniagara_home = " + f.home + "\njdk = " + f.dir + "/jdk8b\nniagara_target = 4.14.0.162\nplugin_version = 7.6.17\n")
	f.wants("block", f.buildTarget("v414"), ExitOK,
		"build.sh: INFO — "+path+" [v414] records niagara_target 4.14.0.162, plugin_version 7.6.17 for Foo: "+
			"building with --target-version 4.14, --plugin-version 7.6.17\n")
	if g := f.call("gradlew"); !strings.Contains(g, "<-Pniagara_home="+f.home+"> <-Porg.gradle.java.installations.paths="+f.dir+"/jdk8b>") ||
		!strings.Contains(g, "<-PniagaraPluginVersion=7.6.17>") || !f.gateTarget("4.14") {
		t.Errorf("gradle %q, gate %q: want the block's home, JDK, plugin and 4.14", g, f.call(gateScript))
	}
}

// Rule: two blocks, two installs: each --target builds against its own home, and BUILD-STATE.md is not edited.
func TestEachBuildTargetBuildsAgainstItsOwnInstall(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.homeIs("4.14.0.162")
	home15 := f.installAt("nh15", "4.15.6.20")
	f.targets("[a]\nniagara_home = " + f.home + "\nniagara_target = 4.14.0.162\nplugin_version = 7.6.17\n" +
		"\n[b]\nniagara_home = " + home15 + "\nniagara_target = 4.15.6.20\nplugin_version = 7.6.22\n")
	f.wants("a", f.buildTarget("a"), ExitOK)
	if g := f.call("gradlew"); !strings.Contains(g, "<-Pniagara_home="+f.home+">") || !f.gateTarget("4.14") {
		t.Errorf("target a: gradle %q, gate %q", g, f.call(gateScript))
	}
	f.write(f.dir+"/calls.log", "")
	f.wants("b", f.buildTarget("b"), ExitOK)
	if g := f.call("gradlew"); !strings.Contains(g, "<-Pniagara_home="+home15+">") ||
		!strings.Contains(g, "<-PniagaraPluginVersion=7.6.22>") || !f.gateTarget("4.15") {
		t.Errorf("target b: gradle %q, gate %q", g, f.call(gateScript))
	}
	if f.read(f.root+"/"+moduleStateFile) != "" {
		t.Errorf("%s was written", moduleStateFile)
	}
}

// Rule: a block whose niagara_home is another major.minor than its niagara_target is exit 10 before gradle,
// naming both and the block.
func TestABuildTargetWithTheHomeOfAnotherVersionIsRefused(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.homeIs("4.14.0.162")
	path := f.targets("[v415]\nniagara_home = " + f.home + "\nniagara_target = 4.15.6.20\n")
	f.wants("mismatch", f.buildTarget("v415"), ExitEnv,
		"is recorded for Niagara 4.15.6.20 (niagara_target in "+path+" [v415]) but niagara_home "+f.home+" is Niagara 4.14.0.162.")
	if f.call("gradlew") != "" {
		t.Errorf("gradle ran:\n%s", f.calls())
	}
}

// Rule: the command line wins over the block, and the block over the environment: a niagara_home argument is the
// home built against, $niagara_home is not; the record of the block still holds the home to its version.
func TestTheCommandLineWinsOverTheBlockAndTheBlockOverTheEnvironment(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.homeIs("4.14.0.162")
	other := f.installAt("other", "4.14.0.200")
	f.targets("[a]\nniagara_home = " + f.home + "\nniagara_target = 4.14\n")
	f.env["niagara_home"] = f.dir + "/not-this"
	f.wants("environment", f.buildTarget("a"), ExitOK)
	if g := f.call("gradlew"); !strings.Contains(g, "<-Pniagara_home="+f.home+">") {
		t.Errorf("the block's home was not used: %q", g)
	}
	f.write(f.dir+"/calls.log", "")
	f.wants("argument", f.run("--install-into-home", "--first-deploy", "--target", "a", "--no-drift-check", "--no-report", f.root, "Foo", other), ExitOK)
	if g := f.call("gradlew"); !strings.Contains(g, "<-Pniagara_home="+other+">") {
		t.Errorf("the argument's home was not used: %q", g)
	}
}

// Rule: the block's record replaces BUILD-STATE.md's, field by field; a --plugin-version of another value is exit 10.
func TestTheBlockRecordReplacesTheBuildStateRecord(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.homeIs("4.14.0.162")
	f.ownState(envelope("Foo", "niagara_target: 4.15.6.20", "plugin_version: 7.6.22"))
	path := f.targets("[a]\nniagara_home = " + f.home + "\nniagara_target = 4.14.0.162\n")
	f.wants("block over state", f.buildTarget("a"), ExitOK, path+" [a] records niagara_target 4.14.0.162")
	if g := f.call("gradlew"); !strings.Contains(g, "<-PniagaraPluginVersion=7.6.22>") {
		t.Errorf("the plugin of BUILD-STATE.md was dropped: %q", g)
	}
	f.targets("[a]\nniagara_home = " + f.home + "\nniagara_target = 4.14\nplugin_version = 7.6.17\n")
	f.wants("flag", f.buildTarget("a", "--plugin-version", "7.6.30"), ExitEnv, "--plugin-version (or NIAGARA_PLUGIN_VERSION) 7.6.30 differs from plugin_version 7.6.17 recorded for Foo in "+path+" [a]")
}

// Rule: an unknown target and a malformed file are exit 10 naming the file and the line or the targets it has,
// before anything runs.
func TestAnUnknownOrMalformedBuildTargetIsRefusedBeforeGradle(t *testing.T) {
	f := newFixture(t)
	f.signs()
	path := f.targets("[a]\nniagara_home = " + f.home + "\n[b]\nniagara_home = " + f.home + "\n")
	f.wants("unknown", f.buildTarget("c"), ExitEnv, `build.sh: FAIL — --target c: `+path+`: no target "c" (the file has: a, b)`)
	f.targets("[a]\nniagara_hom = /x\n")
	f.wants("malformed", f.buildTarget("a"), ExitEnv, "build.sh: FAIL — --target a: "+path+`:2: unknown key "niagara_hom"`)
	if f.call("gradlew") != "" || f.call(preflightScript) != "" {
		t.Errorf("the chain went on after the refusal:\n%s", f.calls())
	}
}

// Rule: with a .build-targets file the target may be one that was never deployed: --target and --first-deploy
// then go together; without the file they still exclude each other, and the deploy record is still read when
// --first-deploy is not given.
func TestBuildTargetsLetATargetBeBuiltBeforeItsFirstDeploy(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.write(f.root+"/"+buildTargetsFile, "[a]\nniagara_home = "+f.home+"\n")
	f.wants("block and first deploy", f.run("--install-into-home", "--first-deploy", "--target", "a", "--no-report", f.root, "Foo"), ExitOK)

	g := newFixture(t)
	g.signs()
	g.wants("no file", g.run("--install-into-home", "--first-deploy", "--target", "a", g.root, "Foo", g.home), ExitUsage,
		"build.sh: --target and --schema-baseline-ref/--first-deploy exclude each other")

	h := newFixture(t)
	h.signs()
	h.write(h.root+"/"+buildTargetsFile, "[a]\nniagara_home = "+h.home+"\n")
	h.wants("block, no deploy record", h.run("--install-into-home", "--target", "a", h.root, "Foo"), ExitUsage,
		"build.sh: --target a: no line for Foo in "+h.root+"/"+deployTargetsFile)
}
