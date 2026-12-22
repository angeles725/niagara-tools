package buildstatefields

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/citeparse"
	"github.com/angeles725/niagara-tools/go/internal/gen"
)

// unbalancedTag is the FAIL text of an evidence tag left open in a ledger fragment, naming its opener.
func unbalancedTag(opener string) string {
	return "unbalanced " + opener + " tag (no closing ] before the next tag or the end of the text)"
}

// nestedOpener is the first [ev: or [deferred: opener in a tag's clause text outside a `code` span ("" for none):
// an opener there means the tag before it never closed. A quoted `[ev:` is code, as citeparse reads it on a line.
func nestedOpener(raw string) string {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '[' || strings.Count(raw[:i], "`")%2 == 1 {
			continue
		}
		for _, o := range []string{"[ev:", "[deferred:"} {
			if strings.HasPrefix(raw[i:], o) {
				return o
			}
		}
	}
	return ""
}

// ledgerTags reads every ledger.d/*.md fragment of the kit at root (none: nothing to check) with the shared
// citeparse scanner (fenced blocks and backticked code are not tags) and FAILs the first evidence tag left
// open: one the scanner reports unterminated, or one whose text swallows the next `[ev:` / `[deferred:`
// opener. Either credits a fold the tag does not name (audit A4).
func ledgerTags(root string) (string, int) {
	dir := root + "/ledger.d"
	if !gen.IsDir(dir) {
		return "", ExitOK
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Sprintf("cannot list %s: %v", dir, err), ExitEnv
	}
	for _, e := range entries { // os.ReadDir sorts by name
		name := e.Name()
		if !strings.HasSuffix(name, ".md") || e.IsDir() {
			continue
		}
		b, err := os.ReadFile(dir + "/" + name)
		if err != nil {
			return fmt.Sprintf("cannot read ledger.d/%s: %v", name, err), ExitEnv
		}
		for _, p := range citeparse.Card(string(b)) {
			opener := "[ev:"
			if p.Deferred {
				// Mutation: LT3-opener -- a fixed "[ev:" label misnames an open [deferred: tag
				opener = "[deferred:"
			}
			// Mutation: LT1-unterminated -- skipping the unterminated case lets an open [ev: tag through
			if p.Unterminated { // Raw already starts with the opener
				return fmt.Sprintf("ledger.d/%s:%d: %s: %s", name, p.Line, unbalancedTag(opener), strings.TrimSpace(p.Raw)), ExitFail
			}
			// Mutation: LT2-nested -- an opener inside the tag text means the previous tag never closed
			// Mutation: LT4-backtick -- a plain substring test FAILs a tag whose text quotes the opener as code
			if nestedOpener(p.Raw) != "" {
				return fmt.Sprintf("ledger.d/%s:%d: %s: %s", name, p.Line, unbalancedTag(opener), opener+" "+strings.TrimSpace(p.Raw)), ExitFail
			}
		}
	}
	return "", ExitOK
}
