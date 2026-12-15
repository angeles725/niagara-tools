package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Whether the station writes an audit record for an invoked action (#1220). A synchronous invoke writes
// Invoked when the Context has a user and the slot has no no-audit flag (ComponentSlotMap.java:1365-1367);
// an async action is posted and the call returns before that line (:1328-1335), and the default post drops
// the Context (BComponent.java:590-593, 4.15 :1259-1262; EngineManager.java:310), so what an async action leaves
// depends
// on its type. The flags are the action slot's own, read from the type registry; a slot that cannot be
// read says unknown, never yes.
const (
	auditYes     = "yes"
	auditNo      = "no"
	auditUnknown = "unknown"

	flagAsync   = 'a'
	flagNoAudit = 'A'

	msgAuditYes     = "station audit: the station records this call as Invoked under the user the server logs in with"
	msgAuditNoFlag  = "station audit: this slot is flagged no-audit: the station records nothing"
	msgAuditAsync   = "station audit: async action: the record depends on the type"
	msgAuditUnread  = "station audit: the flags of this action slot could not be read, so whether the station records the call is unknown"
	msgAuditUnknown = "station audit: async action: the record depends on the type; no case is known for "
)

// asyncAudit is a known async action: the audit it leaves and what the note says.
type asyncAudit struct{ audit, note string }

// asyncCases is the table of async actions whose audit is known, by action name. Paths are in the
// niagara-research corpus: DRV = organized/driver/driver-rt/vineflower/javax/baja/driver, DS =
// organized/docSource/docSource-doc/extracted. The "expected" cases are inferred from the code, not run
// (gap B1477-G1); the n4_invoke_action allow-list reaches only ping today.
var asyncCases = map[string]asyncAudit{
	// ping posts with no Context: DRV/BDevice.java:301-307, DRV/BDeviceNetwork.java:413-415.
	"ping": {auditNo, "ping: the station records nothing (it is posted with no Context)"},
	// upload and download keep the Context in an Invocation: DS/driver-rt/javax/baja/driver/loadable/BLoadable.java:165-170, :175-186.
	"upload":   {auditYes, "upload: a record is expected (read from the code, not run)"},
	"download": {auditYes, "download: a record is expected (read from the code, not run)"},
	// descriptor execute: DS/driver-rt/javax/baja/driver/util/BAbstractDescriptor.java:535-553;
	// schedule execute: DS/schedule-rt/javax/baja/schedule/BControlSchedule.java:460-463.
	"execute": {auditYes, "execute: a record is expected (read from the code, not run)"},
}

// auditOf is the expectation for action on a component of type typ and the note that says it.
func auditOf(c plan.Client, typ, action string) (string, string) {
	flags, ok := actionFlags(c, typ, action)
	switch {
	case !ok:
		return auditUnknown, msgAuditUnread
	case strings.ContainsRune(flags, flagNoAudit):
		return auditNo, msgAuditNoFlag
	case !strings.ContainsRune(flags, flagAsync):
		return auditYes, msgAuditYes
	}
	if known, ok := asyncCases[action]; ok {
		return known.audit, msgAuditAsync + "; " + known.note
	}
	return auditUnknown, msgAuditUnknown + action
}

// actionFlags is the declared flag letters of the action slot, ok false when the registry cannot say.
func actionFlags(c plan.Client, typ, action string) (string, bool) {
	tl, has := c.(plan.TypeLoader)
	if !has || typ == "" {
		return "", false
	}
	slot, err := plan.NewContracts(tl).AnySlot(typ, action)
	if err != nil || slot == nil || get(slot, "st") != "a" {
		return "", false
	}
	f, _ := get(slot, "f").(string) // the station leaves "f" out when there are no flags
	return f, true
}

// addAudit puts the audit note in the dry run's plan and station_audit_expected in the executing reply. It
// adds to a plan that was made; it never turns a plan into a refusal.
func addAudit(c plan.Client, nodes *pyjson.Object, action string, p **plan.Planned) {
	if *p == nil {
		return
	}
	audit, note := auditOf(c, rootType(nodes), action)
	(*p).Notes = append((*p).Notes, note)
	replyKeys(*p).Set("station_audit_expected", audit)
}
