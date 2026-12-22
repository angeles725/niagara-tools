// Package ngdeploy is scripts/ng-deploy.sh: it backs up, builds, checks and copies a Niagara module's jars
// into a station modules directory. It follows the bash tool it replaces line for line: the same lines on
// the same stream, the same exit codes, and the same commands run with the same arguments and environment.
// The differences are declared in changelog.d/2026-11-14-ng-deploy-go.md, and the defects of the bash tool
// fixed since in changelog.d/2026-11-14-ng-deploy-silent-exits.md and 2026-11-15-ng-deploy-atomic-copy.md.
//
// One file per responsibility, in deploy order: options.go (flags and option globals), envload.go (the env
// file), config.go (required settings and paths), programs.go (the programs the run executes), home.go with lock.go, settle.go and isolate.go (NIAGARA_HOME: a mirror, the run locks, and its modules directory
// put back when the deploy stops), expected_signer.go (the signer the module records, read before the build) with signer_required.go (no signer to expect: refused before the build), probe.go (the station jars can be moved), annotations.go (the slotomatic
// reminder), slotomatic.go, build.go, version.go with jarcontent.go and descriptor.go, target.go (the target installation is the Niagara version the jars were compiled against), and schema.go (the two prechecks), verify.go, gate.go,
// asbuilt.go (only the bytes the build left are installed), backup.go (just before the copy), copy.go with aside.go, restore.go, heldopen.go and interrupt.go (the all-or-nothing copy), record.go (the deploy record and the restart reminder), deploytargets.go (the line of --target), buildtargets.go (the block of --target), nextsteps.go (the closing lines). The data lives apart: exit.go, messages.go with messages_copy.go, messages_home.go and messages_lock.go, messages_target.go, patterns.go, usage.txt.
// verifylive.go is the opt-in post-deploy check (--verify-live), and purge.go removes the old backups of a deploy that went through, the last phase.
// Every command goes through proc.go. This file only composes them.
package ngdeploy

import (
	"fmt"
	"os"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// ScriptEnv is the path of the invoked ng-deploy.sh: VERSION and the default verify-module and schema-risk
// tools are found from its directory. The launcher sets it; it is not handed on to the commands the deploy
// runs.
const ScriptEnv = "NG_DEPLOY_SCRIPT"

// deploy is one run: what the phases before decided, for the phases after.
type deploy struct {
	s          cli.Stdio
	scriptDir  string                        // the directory of the invoked ng-deploy.sh
	raw        map[string]string             // the option globals (options.go)
	fileEnv    map[string]string             // what the env file assigned
	byFlag     map[string]bool               // the option globals a flag of the command line set
	buildState string                        // --build-state: the file holding the module's envelope (expected_signer.go)
	block      *buildstatefields.BuildTarget // --target: its block of .build-targets, nil without the file (buildtargets.go)

	module    string // MODULE_NAME
	station   string // STATION_MODULES_DIR
	moduleDir string // <directory of gradlew>/<MODULE_NAME>

	homeDir      string            // <NIAGARA_HOME>/modules when it is a directory, else ""
	niagaraHome  string            // NIAGARA_HOME made absolute once guardHome took it, for gradle
	sameDir      bool              // STATION_MODULES_DIR is that directory
	homeJars     []*stagedJar      // the module's jars there, from the move aside before the build (home.go)
	built        map[string]digest // the jars of build/libs as the build left them, by name (asbuilt.go)
	gradleProps  []string          // -Pk=v of every --gradle-prop, in order (isolate.go)
	childEnv     map[string]string // set over this process's environment for every command after the mirror isolation (isolate.go)
	isolation    []string          // the gradlew arguments of a mirror build after the tasks: --no-daemon (isolate.go)
	locks        []string          // the run locks this run took, in order (lock.go)
	signals      *interrupts       // the watch for the endingSignals, from the first lock on
	saidTwoSteps bool              // the NOTICE of a lock made in two steps was printed (lock.go)
	written      string            // the archive the backup step wrote, else ""
	copied       bool              // the copy went through: the station holds the built jars
	commit       string            // the commit recordDeploy read (HEAD); "" when it could not, and noCommit says why
	noCommit     string            // why commit is empty
	recordNote   string            // the "record:" closing line: what recordTarget did, or how to make it (nextsteps.go)
}

// phases is the deploy after the command line was read; each returns an exit code, or proceed.
var phases = []func(*deploy) int{
	(*deploy).loadEnvFile,
	(*deploy).applyBuildTarget,
	(*deploy).checkSettings,
	(*deploy).checkTestTypes,
	(*deploy).checkVerifyLive,
	(*deploy).applyExpectedSigner,
	(*deploy).exportOptions,
	(*deploy).checkPrograms,
	(*deploy).guardHome,
	(*deploy).checkRecordedTarget,
	(*deploy).probeStation,
	(*deploy).warnNoBackup,
	(*deploy).isolateMirror,
	(*deploy).slotomatic,
	(*deploy).asideHome,
	(*deploy).requireSigner,
	(*deploy).build,
	(*deploy).precheckVersion,
	(*deploy).checkTargetVersion,
	(*deploy).precheckSchema,
	(*deploy).verify,
	(*deploy).gate,
	(*deploy).checkBuilt,
	(*deploy).checkRecord,
	(*deploy).checkStation,
	(*deploy).backup,
	(*deploy).copyJars,
	(*deploy).recordDeploy,
	(*deploy).recordTarget,
	(*deploy).sayNextSteps,
	(*deploy).verifyLive,
	(*deploy).purge,
}

// Main implements ng-deploy.sh; usage.txt carries the usage text and the exit codes.
func Main(args []string, s cli.Stdio) int {
	d := &deploy{s: s, scriptDir: dirname(s.Env(ScriptEnv)), fileEnv: map[string]string{}, byFlag: map[string]bool{}}
	os.Unsetenv(ScriptEnv)
	d.raw = d.defaults()
	if code := d.parseArgs(args); code != proceed {
		return code
	}
	for _, phase := range phases {
		if code := d.interrupted(phase(d)); code != proceed {
			return d.finish(code)
		}
	}
	return d.finish(ExitOK)
}

// say prints one stdout line (a format of messages.go) after the tool's prefix.
func (d *deploy) say(format string, a ...any) { fmt.Fprintf(d.s.Out, prefix+format+"\n", a...) }

// warn prints one stderr line after the tool's prefix.
func (d *deploy) warn(format string, a ...any) { fmt.Fprintf(d.s.Err, prefix+format+"\n", a...) }

// fail prints one ERROR line on stderr and returns code, the exit code of the run.
func (d *deploy) fail(code int, format string, a ...any) int {
	fmt.Fprintf(d.s.Err, errorPrefix+format+"\n", a...)
	return code
}
