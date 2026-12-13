package powersafewrite

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1324). A plain write of a station file (new FileOutputStream(,
// new FileWriter(, Files.write*(, Files.newOutputStream(, a BIFile's getOutputStream() in a class that names a station-file
// anchor is a WARN row naming the missing steps (temp file, sync, atomic move) at the write; a class that holds all three (or
// calls powerSafeSave), names no anchor, writes a servlet response, carries a `// power-safe-ok: <reason>` line above the write
// or sits under a MODULE-MAP.md with a `persistence:` line is clean; a bare marker, an empty or fenced persistence line is not;
// srcTest/; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 10) }
