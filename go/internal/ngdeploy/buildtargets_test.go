package ngdeploy

import (
	"strings"
	"testing"
)

// The tests of .build-targets (#1486): --target <name> names a block of <module root>/.build-targets as well as
// the line of .deploy-targets, and the block sets what the env file sets otherwise: NIAGARA_HOME,
// NIAGARA_USER_HOME, JAVA_HOME and STATION_MODULES_DIR, with niagara_target and plugin_version as the record.

// blocks writes the module's .build-targets file and returns its path.
func (f *fixture) blocks(text string) string {
	f.t.Helper()
	path := f.src + "/.build-targets"
	f.write(path, text)
	return path
}

// station2 is a second station: a Niagara home, and the modules directory of an install of the given version.
func (f *fixture) station2(version string) (home, modules string) {
	f.t.Helper()
	home, modules = f.dir+"/n4b", f.dir+"/stb/modules"
	f.mkdir(home)
	f.zipJar(modules+"/baja.jar", map[string]string{"META-INF/module.xml": `<module name="baja" vendor="Tridium" vendorVersion="` + version + `"/>`})
	return home, modules
}

// Rule: the block of the target replaces the four settings of the env file, and the run uses them: gradle's
// -P arguments, and the station the jars are copied to. One line says what the block set.
func TestABuildTargetBlockSetsTheDeploy(t *testing.T) {
	f := newFixture(t)
	home, modules := f.station2("4.15.6.20")
	f.mkdir(f.dir + "/userb")
	f.mkdir(f.dir + "/jdkb")
	path := f.blocks("[st2]\nniagara_home = " + home + "\nniagara_user_home = " + f.dir + "/userb\njdk = " + f.dir + "/jdkb\nmodules_dir = " + modules + "\n")
	compiledFor(f, "4.15")
	f.want(f.deployTo("st2"), ExitOK,
		"[ng-deploy] build target st2 ("+path+"): NIAGARA_HOME="+home+", NIAGARA_USER_HOME="+f.dir+"/userb, JAVA_HOME="+f.dir+"/jdkb, STATION_MODULES_DIR="+modules+"\n")
	if want := " <-Pniagara_home=" + home + "> <-Pniagara_user_home=" + f.dir + "/userb> <-Porg.gradle.java.installations.paths=" + f.dir + "/jdkb>"; !strings.Contains(f.calls(), want) {
		t.Errorf("gradle did not get the block's settings, want %q in:\n%s", want, f.calls())
	}
	if !f.exists(modules+"/demo-rt.jar") || f.exists(f.modules+"/demo-rt.jar") {
		t.Error("the jar must be copied to the block's modules_dir, not to STATION_MODULES_DIR of the env file")
	}
	if !strings.Contains(f.read(f.targets()), "st2 demo@1.2=") {
		t.Errorf("the deploy record of the same name was not written: %q", f.read(f.targets()))
	}
}

// Rule: a block may hold only some keys; the env file still gives the rest, and a block may give a required setting
// the env file lacks.
func TestABuildTargetBlockWithSomeKeysLeavesTheRestToTheEnvFile(t *testing.T) {
	f := newFixture(t)
	home, _ := f.station2("4.15.6.20")
	f.set("NIAGARA_HOME", "-")
	f.blocks("[st2]\nniagara_home = " + home + "\n")
	f.want(f.deployTo("st2"), ExitOK, "[ng-deploy] build target st2 (")
	if want := " <-Pniagara_home=" + home + "> <-Pniagara_user_home=/n4/user> <-Porg.gradle.java.installations.paths=/n4/jdk8>"; !strings.Contains(f.calls(), want) {
		t.Errorf("want %q in:\n%s", want, f.calls())
	}
}

// Rule: the block's niagara_target is the record of the run: a station of another major.minor is exit 55 naming
// the block, and it replaces the niagara_target of BUILD-STATE.md.
func TestTheBlockNiagaraTargetHoldsTheStation(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	home, modules := f.station2("4.14.0.162")
	path := f.blocks("[st2]\nniagara_home = " + home + "\nmodules_dir = " + modules + "\nniagara_target = 4.15.6.20\n")
	f.ownState(envelope("demo", "niagara_target: 4.14"))
	f.want(f.deployTo("st2"), ExitTargetVersion, "err:[ng-deploy] ERROR niagara_target precheck: demo is recorded for Niagara 4.15.6.20 (niagara_target in "+path+" [st2])")
	if f.calls() != "" || f.exists(modules+"/demo-rt.jar") {
		t.Errorf("something ran after the refusal:\n%s", f.calls())
	}
}

// Rule: the block's plugin_version is handed to gradle as --plugin-version is; a --plugin-version of another value
// is exit 10 naming the block.
func TestTheBlockPluginVersionIsHandedToGradle(t *testing.T) {
	f := newFixture(t)
	path := f.blocks("[st2]\nplugin_version = 7.6.22\n")
	f.want(f.deployTo("st2"), ExitOK)
	if !strings.Contains(f.calls(), "<-PniagaraPluginVersion=7.6.22>") {
		t.Errorf("gradle did not get the plugin version:\n%s", f.calls())
	}
	g := newFixture(t)
	g.blocks("[st2]\nplugin_version = 7.6.22\n")
	g.want(g.deployTo("st2", "--plugin-version", "7.6.30"), ExitEnv,
		"err:[ng-deploy] ERROR --plugin-version 7.6.30 differs from plugin_version 7.6.22 recorded for target st2 in "+strings.Replace(path, f.dir, g.dir, 1)+"\n")
	if g.calls() != "" {
		t.Errorf("something ran after the refusal:\n%s", g.calls())
	}
}

// Rule: an unknown target and a malformed file are exit 10 naming the file, before anything runs.
func TestAnUnknownOrMalformedBuildTargetIsRefusedBeforeAnythingRuns(t *testing.T) {
	f := newFixture(t)
	path := f.blocks("[st1]\njdk = /x\n[st3]\njdk = /y\n")
	f.want(f.deployTo("st2"), ExitEnv, "err:[ng-deploy] ERROR --target st2: "+path+": no target \"st2\" (the file has: st1, st3)\n")
	f.blocks("[st2]\nmodules = /x\n")
	f.want(f.deployTo("st2"), ExitEnv, "err:[ng-deploy] ERROR --target st2: "+path+":2: unknown key \"modules\"")
	if f.calls() != "" || f.exists(f.targets()) {
		t.Errorf("something ran after the refusal:\n%s", f.calls())
	}
}

// Rule: without a .build-targets file, or without --target, the env file decides as before.
func TestWithoutBuildTargetsTheEnvFileDecides(t *testing.T) {
	f := newFixture(t)
	f.want(f.deployTo("st1"), ExitOK)
	if strings.Contains(f.out, "build target") || !strings.Contains(f.calls(), gradleProps) {
		t.Errorf("a target with no file changed the run:\n%s%s", f.out, f.calls())
	}
	g := newFixture(t)
	g.blocks("[st2]\nniagara_home = /elsewhere\n")
	g.want(g.run("--no-backup", "--mode", "C"), ExitOK)
	if strings.Contains(g.out, "build target") || !strings.Contains(g.calls(), gradleProps) {
		t.Errorf("a run with no --target read the file:\n%s%s", g.out, g.calls())
	}
}

// Rule (#1486): the block's expected_signer is the record of the run when BUILD-STATE.md has none, replaces its
// record when it has one, and holds a configured alias: a different one is exit 10 naming the block.
func TestTheBlockExpectedSignerIsTheSignerOfTheDeploy(t *testing.T) {
	f := newFixture(t)
	f.remove(f.src + "/gradle.properties")
	path := f.blocks("[st2]\nexpected_signer = blocksigner\n")
	f.kitState(envelope("demo", "expected_signer: staterecord"))
	f.want(f.deployTo("st2"), ExitOK, "expected signer: blocksigner (expected_signer of demo in "+path+" [st2])\n")
	if f.gateSigner() != "blocksigner" {
		t.Errorf("the gate expects %q, want blocksigner", f.gateSigner())
	}
	g := newFixture(t) // gradle.properties configures acmesigner
	gpath := g.blocks("[st2]\nexpected_signer = blocksigner\n")
	g.want(g.deployTo("st2"), ExitEnv, "err:[ng-deploy] ERROR niagaraSigningAlias=acmesigner is configured",
		"err:records expected_signer: blocksigner ("+gpath+" [st2])")
	if g.calls() != "" {
		t.Errorf("something ran after the refusal:\n%s", g.calls())
	}
}

// Rule (#1486): a deploy of a target with a block ends with the modules path of its install; one with no block, or
// no target, ends as before.
func TestATargetDeployEndsWithTheModulesPathOfItsInstall(t *testing.T) {
	f := newFixture(t)
	_, modules := f.station2("4.15.6.20")
	f.blocks("[st2]\nmodules_dir = " + modules + "\n")
	compiledFor(f, "4.15")
	f.want(f.deployTo("st2"), ExitOK)
	if want := "[ng-deploy] target st2: the install's modules path is " + modules + "\n"; !strings.HasSuffix(f.out, want) {
		t.Errorf("the last line is not %q:\n%s", want, f.out)
	}
	g := newFixture(t)
	g.want(g.deployTo("st1"), ExitOK)
	if strings.Contains(g.out, "modules path") {
		t.Errorf("a deploy with no block printed an install path:\n%s", g.out)
	}
}
