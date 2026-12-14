package buildstatefields

import "testing"

func TestRecordsSigner(t *testing.T) {
	t.Parallel()
	env := func(body string) string { return OpenMarker + "\nmodule: Mod\n" + body + CloseMarker + "\n" }
	for _, c := range []struct {
		name, text string
		want       bool
	}{
		{"an alias", env("expected_signer: CodeSigning\n"), true},
		{"an alias with a comment", env("expected_signer: CodeSigning # the lab alias\n"), true},
		{"unknown", env("expected_signer: unknown\n"), false},
		{"no field", env("target_version: 4.13\n"), false},
		{"an invalid value", env("expected_signer: bad alias!\n"), false},
		{"the field twice", env("expected_signer: A\nexpected_signer: B\n"), false},
		{"no envelope", "expected_signer: CodeSigning\n", false},
		{"the second envelope records one", env("target_version: 4.13\n") + env("expected_signer: A\n"), true},
	} {
		if got := RecordsSigner(c.text); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
