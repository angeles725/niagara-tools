package structure

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/ktssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/signblock"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// AppliesSigning: the script calls id("com.tridium.niagara-signing").
func AppliesSigning(toks []ktssrc.Token) bool {
	for k := 0; k+2 < len(toks); k++ {
		if toks[k].Kind == ktssrc.Ident && toks[k].Text == "id" && toks[k+1].Text == "(" &&
			toks[k+2].Kind == ktssrc.String && toks[k+2].Value == "com.tridium.niagara-signing" {
			return true
		}
	}
	return false
}

// LacksSigningBlock reports whether the source of a root build.gradle.kts applies the signing plugin
// (AppliesSigning) and no line of its code, comments and literal contents dropped, opens a niagaraSigning {}
// block (signblock.Parts[1], the L15 pattern): a root the plugin reads no alias or profile from. A script it
// cannot scan is the error L15 turns into its WARN.
func LacksSigningBlock(src string) (bool, error) {
	toks, err := ktssrc.Tokens(src)
	if err != nil || !AppliesSigning(toks) {
		return false, err
	}
	for _, line := range ktssrc.Code(toks) {
		if signblock.Parts[1].Re.MatchString(line) {
			return false, nil
		}
	}
	return true, nil
}

// recordsSigner reports whether the module's BUILD-STATE.md records an expected_signer other than unknown: L15
// is then a FAIL, not a WARN, since a direct gradlew build of such a module would ship development-key jars
// the station refuses (#1481). An absent or unreadable file records nothing.
func (s *scan) recordsSigner() bool {
	data, err := lint.ReadSidecar(s.root + "/BUILD-STATE.md")
	return err == nil && buildstatefields.RecordsSigner(string(data))
}

// signingRow keeps the human row unchanged. In the selected check's report the first two
// columns are stable even if the path or explanation contains spaces or looks like a rule name.
func (s *scan) signingRow(sev lint.Severity, build, reason string) {
	if !s.signingOnly {
		s.row(sev, build, "L15: "+reason)
		return
	}
	s.out = append(s.out, lint.Finding{Severity: sev, Check: "L15", Path: build, Msg: reason})
}

// signing is L15 on one root build file, read as Kotlin (go/internal/ktssrc): it applies the signing plugin when
// an id("com.tridium.niagara-signing") call is code, and the block's names are matched on the code lines, comments
// dropped and literal contents removed. A file it cannot read or scan leaves a visible row, never a silent skip.
func (s *scan) signing(build string) {
	data, err := lint.ReadSidecar(build)
	if err != nil {
		s.signingRow(lint.Warn, build, "could not scan the root for the signing block (awk exit 2: awk: fatal: cannot open file `"+
			build+"' for reading: "+strerror.Text(err)+") — signing block unchecked")
		return
	}
	toks, err := ktssrc.Tokens(string(data))
	if err != nil {
		s.signingRow(lint.Warn, build, "could not scan the root for the signing block ("+err.Error()+") — signing block unchecked")
		return
	}
	if !AppliesSigning(toks) {
		return
	}
	code := ktssrc.Code(toks)
	if miss := signblock.Missing(code); len(miss) > 0 {
		sev := lint.Warn
		if s.recordsSigner() {
			sev = lint.Unset // a module that records its signer must not sign with the development key (#1481)
		}
		s.signingRow(sev, build, "applies com.tridium.niagara-signing without (uncommented) "+strings.Join(miss, ", ")+
			" — add signingServices { signingProfileFactory { allowDefaultProfile.set(false) } } + niagaraSigning { aliases; signingProfileFile } (templates/signing-root.gradle.kts)")
	}
}
