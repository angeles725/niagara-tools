package bqlunbounded

// The waiver comment of one query: `// lint-bql-unbounded: <reason>`.

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
)

const marker = "lint-bql-unbounded:"

// commentAt finds where the // comment of a line starts, or -1. Java reads it with javasrc.LineCommentAt, which knows
// "..." and '...' only; a JavaScript line also has `...` templates, whose apostrophe would open a quote that never
// closes there, so a .js line is read by jssrc.LineCommentAt.
func commentAt(js bool) func(string) int {
	if js {
		return jssrc.LineCommentAt
	}
	return javasrc.LineCommentAt
}
