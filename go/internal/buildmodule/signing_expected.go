package buildmodule

import (
	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/modjar"
)

// kitStateFile is the kit's committed BUILD-STATE source, relative to the toolbelt directory: the file
// build.sh reads the module's envelope from unless --build-state names another or the module root holds
// its own BUILD-STATE.md (staterecord.go).
const kitStateFile = "../BUILD-STATE.src.md"

// applyExpectedSigner reads the module's optional expected_signer (BUILD-STATE envelope, see
// buildstatefields.ExpectedSigner) and applies it before anything runs (#1131). The precedence: an alias
// configured by --gradle-prop, $ORG_GRADLE_PROJECT_niagaraSigningAlias or gradle.properties
// (modjar.ConfiguredAlias) must equal the record, or the chain ends (exit 10) naming both; with none
// configured the record is handed to gradle as -PniagaraSigningAlias, so every later step (the signing block
// check, the key listing, the gate's signed row) sees it as the configured alias. A field that is absent or
// `unknown`, a module with no envelope, or a default file that is missing change nothing; a malformed record of
// the module (buildstatefields.ExpectedSigner) is exit 10 whatever alias is configured. The expected_signer of
// the block --target names in .build-targets replaces the record of the file (#1486).
func (b *build) applyExpectedSigner() int {
	file, text, code := b.stateRecord()
	if code != proceed {
		return code
	}
	in := buildstatefields.SignerInput{Text: text, File: file, Module: b.opt.mod,
		Configured: func() string { return modjar.ConfiguredAlias(b.opt.gradleProps, b.s.Env, b.gradleRoot) }}
	if b.block != nil {
		in.BlockSigner, in.BlockLabel = b.block.Signer, b.blockLabel()
	}
	dec, err := buildstatefields.ResolveSigner(in)
	switch {
	case err != nil:
		b.warn(msgSignerInvalid, err.Error(), file)
		return ExitEnv
	case dec.Pick == buildstatefields.SignerAdopt:
		b.opt.gradleProps = append(b.opt.gradleProps, "-P"+modjar.AliasProperty+"="+dec.Recorded)
		b.say(msgSignerFromRecord, dec.Recorded, b.opt.mod, dec.From)
	case dec.Pick == buildstatefields.SignerMismatch:
		b.warn(msgSignerMismatch, dec.Configured, b.opt.mod, dec.Recorded, dec.From)
		return ExitEnv
	}
	return proceed
}
