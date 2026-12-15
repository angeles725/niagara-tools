package ngdeploy

import "strings"

// requireSigner refuses, with exit 10 before the build, a deploy whose gate would accept any signature: no
// niagaraSigningAlias is configured, the module records no expected_signer, and no jar of the station or of
// <NIAGARA_HOME>/modules names one signer (a first deploy, the development key, two signers, a damaged jar).
// Trusting whatever the first deploy carries is how a wrong key gets recorded as the station's own, so the
// operator records the signer (the deploy only reads that record, never writes it) or confirms with
// --accept-any-signer, and the run then goes on with the warning after the gate's rows. It runs after the
// jars of <NIAGARA_HOME>/modules are aside, which the signer of a jar there before the build needs, and
// asks nothing of a run that has no gate (--no-gate, a mode without the -rt jar).
func (d *deploy) requireSigner() int {
	if d.isOn(optNoGate) || !d.hasProfile("rt") || d.isOn(optAnySigner) {
		return proceed
	}
	signer, warning := d.expectedSigner()
	if signer != "" || warning == "" {
		return proceed
	}
	return d.fail(ExitEnv, msgSignerRefused, strings.TrimPrefix(warning, "WARN "))
}
