package buildstatefields

import "testing"

// Rule (#1486): a block may record expected_signer, the alias the jars of that install are signed with, as the
// envelope of BUILD-STATE.md does; `unknown` is no record, as there.
func TestParseBuildTargetsReadsTheExpectedSigner(t *testing.T) {
	t.Parallel()
	got, err := ParseBuildTargets("[a]\nexpected_signer = acme.sign-1\n[b]\nexpected_signer = unknown\n[c]\njdk = /x\n")
	if err != nil || len(got) != 3 || got[0].Signer != "acme.sign-1" || got[1].Signer != "" || got[2].Signer != "" {
		t.Errorf("got %+v, %v; want the alias of a only", got, err)
	}
}

// Rule: a signer that is not an alias is refused naming the line, as the envelope's field is.
func TestParseBuildTargetsRefusesABadExpectedSigner(t *testing.T) {
	t.Parallel()
	_, err := ParseBuildTargets("[a]\nexpected_signer = a b\n")
	want := `line 2: expected_signer "a b" is not ` + SignerPattern
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %q", err, want)
	}
	if _, err = ParseBuildTargets("[a]\nexpected_signer = x\nexpected_signer = y\n"); err == nil {
		t.Error("the key twice was accepted")
	}
}
