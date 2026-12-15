package buildstatefields

// SignerPick says what a tool does with the signer a module records.
type SignerPick int

const (
	SignerNone     SignerPick = iota // nothing is recorded: change nothing
	SignerMatch                      // the configured alias is the recorded one
	SignerAdopt                      // no alias is configured: the recorded one becomes the configured alias
	SignerMismatch                   // another alias is configured: the tool stops, naming both
)

// SignerInput is what ResolveSigner decides from. File is the BUILD-STATE file Text was read from ("" when
// there is none); BlockSigner is the expected_signer of the .build-targets block --target names ("" when
// there is no block or it sets none), BlockLabel the block as a message names it. Configured reads the
// niagaraSigningAlias the build would use; it is called only when a signer is recorded.
type SignerInput struct {
	Text, File, Module      string
	BlockSigner, BlockLabel string
	Configured              func() string
}

// SignerDecision is the outcome: Recorded is the signer the module records, From the file (or block label)
// that says so, Configured the alias that is configured (set for SignerMatch and SignerMismatch).
type SignerDecision struct {
	Pick                       SignerPick
	Recorded, From, Configured string
}

// ResolveSigner owns the precedence build-module and ng-deploy apply before anything runs (#1131, #1149,
// #1486): a malformed record of the module in File is an error whatever else is set; the signer of the block
// replaces the record of the file; a recorded signer is then compared with the configured alias: equal is
// SignerMatch, none configured is SignerAdopt, another is SignerMismatch. A field that is absent or `unknown`,
// no envelope of the module and no File record nothing (SignerNone). The caller words the messages, hands the
// adopted alias to gradle and picks its exit codes.
func ResolveSigner(in SignerInput) (SignerDecision, error) {
	d := SignerDecision{From: in.File}
	if in.File != "" {
		var err error
		if d.Recorded, err = ExpectedSigner(in.Text, in.Module); err != nil {
			return SignerDecision{}, err
		}
	}
	if in.BlockSigner != "" {
		d.Recorded, d.From = in.BlockSigner, in.BlockLabel
	}
	if d.Recorded == "" {
		return SignerDecision{}, nil
	}
	switch d.Configured = in.Configured(); d.Configured {
	case d.Recorded:
		d.Pick = SignerMatch
	case "":
		d.Pick = SignerAdopt
	default:
		d.Pick = SignerMismatch
	}
	return d, nil
}
