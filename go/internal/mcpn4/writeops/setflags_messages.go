package writeops

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// The texts of n4_set_flags: its plan notes and its refusals (data; the logic is in setflags.go
// and setflags_current.go).

// Why a slot's current flags cannot be read from its type contract.
const (
	flagsNoRegistry = "this client cannot read the station's type definitions (registry channel)"
	flagsNoType     = "the component has no type"
	flagsNotAString = "the station sent flags that are not a string"
)

func flagsChangeNote(slot, ord, current, requested string) string {
	return "flags of slot " + pyjson.StrRepr(slot) + " on " + ord + ": current " + shownFlags(current) +
		" -> requested " + shownFlags(requested)
}

func flagsNoSlotMsg(slot, ord, typ string) string {
	return "slot " + pyjson.StrRepr(slot) + " does not exist on " + ord + ": the station does not list it and its type " +
		typ + " does not declare it; check the name with n4_read_slots"
}

func flagsNothingToDoMsg(slot, ord, current string) string {
	return "slot " + pyjson.StrRepr(slot) + " on " + ord + " already has flags " + shownFlags(current) + ": nothing to do"
}

func flagsUnknownMsg(slot, ord, why string) string {
	return "cannot determine the current flags of slot " + pyjson.StrRepr(slot) + " on " + ord +
		": the station sends no flags for it and " + why + "; it may be a frozen slot at the flags its type " +
		"declares, and without them no faithful inverse exists, so nothing is planned"
}

func flagsMalformedMsg(slot, ord string) string {
	return "cannot determine the current flags of slot " + pyjson.StrRepr(slot) + " on " + ord + ": " + flagsNotAString
}

func flagsChangedSinceMsg(slot any, ord string, batch any, wrote, now string) string {
	return "the flags of slot " + pyjson.Repr(slot) + " on " + ord + " changed since batch " + pyjson.Str(batch) +
		" set them (the batch set " + shownFlags(wrote) + ", the station now holds " + shownFlags(now) +
		"): refusing to overwrite a later change. Restore them by hand with n4_set_flags if that is still wanted"
}

// flagsUndescribedNote warns that a slot taken for a dynamic one may be a frozen slot of a type the
// station left undescribed.
func flagsUndescribedNote(slot, typ, end string) string {
	return "slot " + pyjson.StrRepr(slot) + " carries no flags and " + typ + " declares no such slot, so it is taken as a " +
		"dynamic slot with no flags; but the contract walk ended at " + pyjson.StrRepr(end) + ", which the station " +
		"answered with no contract, so it may be a frozen slot of an undescribed type at flags nobody can read: " +
		"then the inverse \"\" (and the rollback) would not restore them; read the slot's flags another way first"
}

// flagsNoAuditRefusalMsg is the dry run's refusal to add the no-audit flag without allow_no_audit.
func flagsNoAuditRefusalMsg(slot, ord string) string {
	return "refusing to add the no-audit flag (A) to slot " + pyjson.StrRepr(slot) + " on " + ord +
		": a slot with that flag leaves the station's audit trail, so writes to it and invocations of it are " +
		"not recorded in AuditHistory, whoever the user is; pass allow_no_audit=true to accept that"
}

// noAuditNote is the plan note of a change (or a rollback) that leaves a slot with the no-audit flag.
func noAuditNote(slot, ord string) string {
	return "slot " + pyjson.StrRepr(slot) + " on " + ord + " leaves the audit trail (flag A, no-audit): writes to it " +
		"and invocations of it will not be recorded in AuditHistory"
}
