package jobsubmitcallback

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// callbacks maps the index in decls of every callback method to how a row names it (linescan.Callbacks, shared with
// lint-tags-hot-path).
func callbacks(toks []javasrc.Token, decls []javasrc.Decl) map[int]string {
	return linescan.Callbacks(toks, decls)
}
