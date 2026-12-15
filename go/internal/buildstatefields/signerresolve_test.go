package buildstatefields

import "testing"

// Every precedence case the two tools that apply expected_signer share (build-module and ng-deploy): a
// malformed record of the module is an error before anything else; the signer of the block --target names
// replaces the record of the file; the record is then compared with the alias that is configured.
func TestResolveSignerPrecedence(t *testing.T) {
	t.Parallel()
	const file, label = "/m/BUILD-STATE.md", "/m/.build-targets [bench]"
	other := "<!-- build-state.v1 -->\nmodule: Bar\nexpected_signer: bad alias\n<!-- /build-state.v1 -->\n" +
		signerState("expected_signer: acme")
	for _, c := range []struct {
		name, text, file, block, configured string
		want                                SignerDecision
		wantErr                             bool
		wantAsked                           bool // Configured is read only when something is recorded
	}{
		{name: "no file, no block", want: SignerDecision{Pick: SignerNone}},
		{name: "no envelope of the module", text: "# nothing\n", file: file, configured: "x",
			want: SignerDecision{Pick: SignerNone}},
		{name: "field absent", text: signerState(""), file: file, want: SignerDecision{Pick: SignerNone}},
		{name: "unknown records nothing", text: signerState("expected_signer: unknown"), file: file,
			configured: "x", want: SignerDecision{Pick: SignerNone}},
		{name: "none configured adopts the record", text: signerState("expected_signer: acme"), file: file,
			wantAsked: true, want: SignerDecision{Pick: SignerAdopt, Recorded: "acme", From: file}},
		{name: "configured equal to the record", text: signerState("expected_signer: acme"), file: file,
			configured: "acme", wantAsked: true,
			want: SignerDecision{Pick: SignerMatch, Recorded: "acme", From: file, Configured: "acme"}},
		{name: "configured differs from the record", text: signerState("expected_signer: acme"), file: file,
			configured: "other", wantAsked: true,
			want: SignerDecision{Pick: SignerMismatch, Recorded: "acme", From: file, Configured: "other"}},
		{name: "the comparison is exact", text: signerState("expected_signer: acme"), file: file,
			configured: "ACME", wantAsked: true,
			want: SignerDecision{Pick: SignerMismatch, Recorded: "acme", From: file, Configured: "ACME"}},
		{name: "malformed record is an error whatever is configured", text: signerState("expected_signer: a b"),
			file: file, configured: "a b", wantErr: true},
		{name: "malformed record is an error even with a block", text: signerState("expected_signer: a b"),
			file: file, block: "acme", wantErr: true},
		{name: "twice is an error", text: signerState("expected_signer: a\nexpected_signer: b"), file: file,
			wantErr: true},
		{name: "another module's malformed envelope is not this module's business", text: other, file: file,
			wantAsked: true, want: SignerDecision{Pick: SignerAdopt, Recorded: "acme", From: file}},
		{name: "block replaces the record", text: signerState("expected_signer: acme"), file: file, block: "bench",
			configured: "bench", wantAsked: true,
			want: SignerDecision{Pick: SignerMatch, Recorded: "bench", From: label, Configured: "bench"}},
		{name: "block replaces the record: mismatch names the block", text: signerState("expected_signer: acme"),
			file: file, block: "bench", configured: "acme", wantAsked: true,
			want: SignerDecision{Pick: SignerMismatch, Recorded: "bench", From: label, Configured: "acme"}},
		{name: "block applies without a file", block: "bench", wantAsked: true,
			want: SignerDecision{Pick: SignerAdopt, Recorded: "bench", From: label}},
		{name: "block replaces unknown", text: signerState("expected_signer: unknown"), file: file, block: "bench",
			wantAsked: true, want: SignerDecision{Pick: SignerAdopt, Recorded: "bench", From: label}},
		{name: "a block with no signer leaves the record", text: signerState("expected_signer: acme"), file: file,
			wantAsked: true, want: SignerDecision{Pick: SignerAdopt, Recorded: "acme", From: file}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			asked := false
			got, err := ResolveSigner(SignerInput{Text: c.text, File: c.file, Module: "Foo",
				BlockSigner: c.block, BlockLabel: label,
				Configured: func() string { asked = true; return c.configured }})
			if (err != nil) != c.wantErr {
				t.Fatalf("error = %v, want error %v", err, c.wantErr)
			}
			if got != c.want {
				t.Errorf("decision = %+v, want %+v", got, c.want)
			}
			if asked != c.wantAsked {
				t.Errorf("configured alias read = %v, want %v", asked, c.wantAsked)
			}
		})
	}
}
