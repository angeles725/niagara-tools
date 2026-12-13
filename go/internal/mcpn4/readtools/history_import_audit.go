package readtools

import (
	"sort"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_history_import_audit (#1225): the NiagaraNetwork history imports with the age of their last success. A trigger
// that fires while the remote station is down is dropped, not retried (BAbstractDescriptor.java:229-233); the
// 15-minute retry covers only descriptors already in fault (BDescriptorDeviceExt.java:28, :49-58), so the
// Supervisor copy of a history can be a day old and everything reads healthy. When an import does run it resumes at
// the last local timestamp plus 1 ms (BNiagaraHistoryImport.java:104-113): data is delayed, not lost. Read-only: one BQL
// for the imports, one for the stations (the owner's status), on the station's own clock. No plan, no token,
// nothing journaled, and no execute on an import.

const (
	hiaDefaultLimit = 100
	hiaImportType   = "niagaraDriver:NiagaraHistoryImport"
	hiaNote         = "A history import whose trigger fires while its remote station is down is dropped, not retried: the descriptor " +
		"shows no fault, and the next run is the next trigger, often a day later. When it does run it resumes at the last local " +
		"timestamp plus 1 ms, so data is delayed, not lost. The age is read against the station's own clock. overdue is judged only when " +
		"max_age is given (this tool does not parse every trigger form). The manual fix is to invoke execute on the import: a write " +
		"this tool does not make."
	hiaLiveCheck = "The type niagaraDriver:NiagaraHistoryImport and its columns (enabled, status, state, lastAttempt, lastSuccess, " +
		"lastFailure, faultCause, executionTime) come from BAbstractDescriptor and are not run on a station with history imports."
)

// hiaSlots are the columns of the import query, by position.
var hiaSlots = []string{"enabled", "status.bits", "state", "lastAttempt.encodeToString", "lastSuccess.encodeToString",
	"lastFailure.encodeToString", "faultCause", "executionTime"}

// HistoryImportAudit is n4_history_import_audit.
func (t *Tools) HistoryImportAudit(args *pyjson.Object) (*pyjson.Object, error) {
	base := strArg(args, "base", RootOrd)
	slot, err := bql.BaseSlot(base)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	var maxAge time.Duration
	if text := strArg(args, "max_age", ""); text != "" {
		var ok bool
		if maxAge, ok = bql.ParseSpan(text); !ok {
			return nil, toolError("max_age must be a span such as 26h, 90m or 2d, got %s", pyjson.StrRepr(text))
		}
	}
	r := &hiaRun{t: t, maxAge: maxAge, limit: intArg(args, "limit", hiaDefaultLimit), notes: []any{}}
	if r.now, err = r.clock(); err != nil {
		return nil, err
	}
	imports, err := r.read(bql.StationSlot + slot)
	if err != nil {
		return nil, err
	}
	t.recordRead("n4_history_import_audit", "base", args, len(r.items))
	out := obj("base", base, "status", "ok", "now", orNilTime(r.now), "max_age", nilIfEmpty(strArg(args, "max_age", "")),
		"imports", imports, "flag_counts", r.counts(), "notes", r.notes, "note", hiaNote, "live_check", hiaLiveCheck)
	return out, nil
}

// orNilTime is the time as encoded text, nil for the zero time.
func orNilTime(at time.Time) any {
	if at.IsZero() {
		return nil
	}
	return at.Format(time.RFC3339Nano)
}

// sortFlagged puts the imports with a flag first, then by path, so a cut keeps the ones to look at.
func sortFlagged(items []*pyjson.Object) {
	flagged := func(o *pyjson.Object) bool { return len(lookup(o, "flags").([]any)) > 0 }
	sort.SliceStable(items, func(i, j int) bool {
		if fi, fj := flagged(items[i]), flagged(items[j]); fi != fj {
			return fi
		}
		return pyjson.Str(lookup(items[i], "ord")) < pyjson.Str(lookup(items[j], "ord"))
	})
}
