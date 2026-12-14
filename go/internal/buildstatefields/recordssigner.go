package buildstatefields

// RecordsSigner reports whether any envelope of a BUILD-STATE.md text records an expected_signer that is a
// valid alias other than `unknown`: the module then declares which signature its jars must carry (#1481). A
// malformed value records nothing here; CheckSigners names it.
func RecordsSigner(text string) bool {
	for _, e := range signerEnvelopes(text) {
		if len(e.values) == 1 && e.values[0] != SignerUnknown && ValidSigner(e.values[0]) {
			return true
		}
	}
	return false
}
