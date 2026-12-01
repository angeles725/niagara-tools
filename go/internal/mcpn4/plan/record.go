package plan

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/token"
)

// record is _record: one audit line; false when it could not be written.
func (e *Engine) record(name string, args *pyjson.Object, batchID any, outcome, reason string) bool {
	dry, ok := args.Get("dry_run")
	if !ok {
		dry = true
	}
	return e.State.Audit.Append(obj("ts", session.Now(), "tool", name, "batch_id", batchID, "dry_run", dry,
		"outcome", outcome, "reason", e.Ctx.Scrub(reason), "args_redacted", token.Redact(args))) == nil
}
