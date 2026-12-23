package typespec

import (
	"errors"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
)

// readOwn is the module's own types and lexicon keys, under root and around it, with what of them could not be
// read in the types' Unread.
func readOwn(root string) (indexed.Own, map[string]map[string]bool) {
	own := indexed.ReadOwn(root)
	lex := ownLexicons(root, &own)
	return own, lex
}

// incomplete fails a scan of the root closed (exit 3) when one of the module's own sources could not be read: the
// sibling and parent folders are read but not scanned, and a lexicon is never scanned.
func (r rule) incomplete(out []lint.Finding, err error) ([]lint.Finding, error) {
	if err == nil && len(r.own.Unread) > 0 {
		err = errors.New("cannot read " + r.own.Unread[0])
	}
	return out, err
}
