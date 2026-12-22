package historynullcontext

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1209 and its comment). In request-serving code (a file naming a
// servlet, WebOp, an RPC or a server-side call handler, or a do<Action> method): history-edit, a method that opens a history
// connection with a null Context (getDbConnection(null), getConnection(null), (Context) null) and calls update, clearAllRecords,
// clearOldRecords, deleteHistory or deleteHistories; history-read, a scan or timeQuery on a connection the method opened, or a
// getRelation with no Context or a null one, with no hasOperatorRead() test before it (a Context on the connection does not
// filter a read); ack-no-class-check, an ackAlarm call or invoke(ackAlarm, ...) with no check( or getPermissions( before it.
// A file that serves no request is clean; a "// history-ctx-ok: <reason>" line directly above waives a row (a bare marker
// does not); srcTest/ is not read; exit 1 under --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 10) }
