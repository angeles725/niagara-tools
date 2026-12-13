package backupexcluded

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1306). In a class that names a station-file anchor, a string
// literal whose file name contains backup (any case), ends in .hdb, .adb or .lock, starts with console. or config.bog.b is
// a WARN row naming the exclude pattern; one under file:^^history, alarm, webFileCache or dataRecovery (or a relative
// history/... with getStationHome) is a WARN row naming the folder; a name built at run time, a name that matches no
// exclude, file:^history (the shared folder), text with spaces and a class with no anchor are clean; a
// `// backup-excluded-ok: <reason>` line above waives a row, a bare or trailing marker does not; srcTest/; usage and the empty
// root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
