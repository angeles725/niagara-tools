package ngdeploy

import (
	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/modjar"
)

// buildStateFlag names the file that holds the module's build-state.v1 envelope, as build.sh's --build-state
// does; without it the module root's own BUILD-STATE.md, else the kit's BUILD-STATE.src.md, is read
// (stateRecord). It is a flag only: --gradle-prop and --plugin-version, the other options of the command line
// that have no env-file key, are its siblings.
const buildStateFlag = "--build-state"

// kitStateFile is the kit's committed BUILD-STATE source, from the scripts directory.
const kitStateFile = "../build-n4-module-kit/BUILD-STATE.src.md"

// buildStateFile reads the value of --build-state into the file applyExpectedSigner reads; an empty one is no
// file, not the default one (build.sh refuses it the same way).
func (d *deploy) buildStateFile(rest []string) int {
	if len(rest) == 0 {
		return d.fail(ExitEnv, msgNeedsArgument, buildStateFlag)
	}
	if rest[0] == "" {
		return d.fail(ExitEnv, msgBuildStateEmpty, buildStateFlag)
	}
	d.buildState = rest[0]
	return proceed
}

// applyExpectedSigner reads the module's optional expected_signer (buildstatefields.ExpectedSigner, the
// reader build.sh uses) before anything runs, and decides the signer as build.sh does (#1149): an alias
// configured by --gradle-prop, ORG_GRADLE_PROJECT_niagaraSigningAlias or gradle.properties
// (modjar.ConfiguredAlias) must equal the record, or the deploy stops (exit 10) naming both; with none
// configured the record becomes the configured alias, handed to gradle as -PniagaraSigningAlias, so the build
// signs with it and expectedSigner (signers.go) returns it, never the signer of a deployed jar. A field that
// is absent or `unknown`, a module with no envelope, or a default file that is missing change nothing; a
// malformed record of the module, and a --build-state file that cannot be read, are exit 10. The
// expected_signer of the block --target names in .build-targets replaces the record of the file (#1486).
func (d *deploy) applyExpectedSigner() int {
	file, text, code := d.stateRecord()
	if code != proceed {
		return code
	}
	in := buildstatefields.SignerInput{Text: text, File: file, Module: d.module,
		Configured: func() string { return modjar.ConfiguredAlias(d.gradleProps, d.env, dirname(d.env("GRADLEW_PATH"))) }}
	if d.block != nil {
		in.BlockSigner, in.BlockLabel = d.block.Signer, d.blockLabel()
	}
	dec, err := buildstatefields.ResolveSigner(in)
	switch {
	case err != nil:
		return d.fail(ExitEnv, msgSignerInvalid, err.Error(), file)
	case dec.Pick == buildstatefields.SignerAdopt:
		d.gradleProps = append(d.gradleProps, "-P"+modjar.AliasProperty+"="+dec.Recorded)
		d.say(msgSignerFromRecord, dec.Recorded, d.module, dec.From)
	case dec.Pick == buildstatefields.SignerMismatch:
		return d.fail(ExitEnv, msgSignerMismatch, dec.Configured, d.module, dec.Recorded, dec.From)
	}
	return proceed
}
