package historyliteralname

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1302). setHistoryName(BFormat.make("<text>")) in Java and a
// `<p name="historyName" ... v="<text>"/>` line of an XML, bog or palette file are WARN rows when <text> holds no %; a pattern
// (%parent.name%, %parent.parent.name%_%parent.name%), a non-literal argument, an empty value, another property, a comment and
// a string are clean; a `history-name-ok: <reason>` comment on the line above waives a row, a bare or trailing marker does
// not; srcTest/; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
