package writeops

import (
	"math/big"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// verify_audit of n4_set_schedule (#1338): after the write, the read-back and the settle poll, the
// audit rows of the schedule written by the session's account since the plan was made. It is n4_read_audit's
// read (bql.AuditWhere, the AuditHistory of the station) with the target, the user and the start fixed by
// the call, one request bounded by audit_limit. The rows prove who wrote; their absence proves nothing,
// and the reply says so. The editor's save was seen to leave one Changed row per changed leaf (the record
// of block 1490, live-2026-11-30); the rows a BOX set of a whole day leaves have not been observed.

const (
	auditDefaultLimit = 100
	auditMaxLimit     = 1000
	auditTimeout      = 30
	auditRowBytes     = 2048 // bytes read per requested row, as n4_read_audit bounds its read
	auditSinceLayout  = "2006-01-02T15:04:05.000Z"
)

// auditLimits is what the reply says audit_found does not show, as data.
var auditLimits = []any{
	"no rows proves nothing: the audit history keeps 500 records by default and rolls, and a write path " +
		"whose Context has no user name writes no audit record",
	"rows from another path are not claimed: these are the rows of this schedule (or anything below it) by " +
		"this account since the plan was made, whatever wrote them",
	"rows found show who wrote, not that nobody else's change was lost: a lost update is an ordinary " +
		"Changed row",
	"slot names are paths under the schedule (one row per changed leaf for the editor's save); the rows a " +
		"BOX set of a whole day leaves have not been observed on a station",
}

// auditSpec is the audit read a plan asked for: the history, the schedule, the account, when the plan
// began and the row bound. user and station are "" when the session did not record them.
type auditSpec struct {
	station, user string
	since         time.Time
	limit         int
}

// scheduleData is the plan's private data when it carries an audit read: what the read-back compares
// and what to read after it. Without verify_audit the data is the want object alone.
type scheduleData struct {
	want  *pyjson.Object
	audit *auditSpec
}

// dataOf is the want object of a schedule plan and its audit spec (nil: none asked).
func dataOf(p *plan.Planned) (*pyjson.Object, *auditSpec) {
	if d, ok := p.Data.(*scheduleData); ok {
		return d.want, d.audit
	}
	return p.Data.(*pyjson.Object), nil
}

// auditSpecOf is the audit read args ask for (nil: none), or the refusal of a malformed argument.
// It reads nothing, so a refusal comes before the station is asked anything.
func auditSpecOf(args *pyjson.Object, sess *session.Session) (*auditSpec, error) {
	raw, given := args.Get("verify_audit")
	on, isBool := raw.(bool)
	if given && !isBool {
		return nil, plan.ToolError("verify_audit: must be true or false")
	}
	limit, err := auditLimitOf(args)
	if err != nil || !on {
		return nil, err
	}
	spec := &auditSpec{since: bql.Now().UTC(), limit: limit}
	if sess != nil {
		spec.station, spec.user = sess.StationName, sess.User
	}
	return spec, nil
}

// auditLimitOf is audit_limit: a whole number from 1 to 1000, default 100.
func auditLimitOf(args *pyjson.Object) (int, error) {
	raw, given := args.Get("audit_limit")
	if !given {
		return auditDefaultLimit, nil
	}
	if n, ok := raw.(pyjson.Number); ok {
		if v, whole := n.BigInt(); whole && v.Cmp(big.NewInt(1)) >= 0 && v.Cmp(big.NewInt(auditMaxLimit)) <= 0 {
			return int(v.Int64()), nil
		}
	}
	return 0, plan.ToolError("audit_limit: must be a whole number from 1 to 1000 (the most audit rows verify_audit returns)")
}

// schedulePlanWith is schedulePlan that also takes the audit read (verify_audit) and the session it is
// read as; a malformed audit argument is refused before the schedule is loaded.
func schedulePlanWith(c plan.Client, args *pyjson.Object, _ *plan.State, sess *session.Session) (*plan.Planned, error) {
	spec, err := auditSpecOf(args, sess)
	if err != nil {
		return nil, err
	}
	p, err := schedulePlan(c, args)
	if err != nil || spec == nil {
		return p, err
	}
	p.Data = &scheduleData{want: p.Data.(*pyjson.Object), audit: spec}
	addNotes(p, "verify_audit: after the write the audit rows of this schedule by the session's account since the write began "+
		"are read (one read-only request, at most "+itoa(spec.limit)+" rows); no rows proves nothing")
	return p, nil
}

// auditReply reads the audit rows the write left and puts audit_found in the reply: the rows, or null
// and a note when the read cannot be made. It never fails the write.
func auditReply(c plan.Client, args *pyjson.Object, p *plan.Planned, spec *auditSpec) {
	found, why := readAuditFound(c, args, spec)
	if found == nil {
		replyKeys(p).Set("audit_found", nil)
		replyNotes(p, "verify_audit: the audit rows could not be read ("+why+"); the write is not affected")
		return
	}
	replyKeys(p).Set("audit_found", found)
}

// readAuditFound is audit_found, or nil and the reason.
func readAuditFound(c plan.Client, args *pyjson.Object, spec *auditSpec) (*pyjson.Object, string) {
	r, ok := c.(ordReader)
	if !ok {
		return nil, "this client cannot read an ORD"
	}
	if spec.user == "" {
		return nil, "the session's account name is not recorded, so the rows cannot be narrowed to it"
	}
	target := str(args, "ord")
	where, err := bql.AuditWhere(bql.AuditFilter{Target: target, User: spec.user})
	if err != nil {
		return nil, err.Error()
	}
	id, err := bql.ResolveHistoryId(bql.AuditHistoryName, spec.station)
	if err != nil {
		return nil, err.Error()
	}
	since := spec.since.Format(auditSinceLayout)
	params, err := bql.HistoryParams("", since, "")
	if err != nil {
		return nil, err.Error()
	}
	ord, err := bql.ComposeFilteredHistoryOrd(id, params, bql.AuditRecordsQuery, where, bql.AuditOrder)
	if err != nil {
		return nil, err.Error()
	}
	text, cut, err := r.GetOrd(ord, auditTimeout, min(bql.MaxResponseBytes, 4096+spec.limit*auditRowBytes))
	if err != nil {
		return nil, err.Error()
	}
	if cut {
		text = bql.CompleteRecords(text)
	}
	columns, rows, capped, err := bql.ParseCSV(text, spec.limit, []int{})
	if err != nil {
		return nil, err.Error()
	}
	keyed, err := bql.ByPosition(columns, rows, bql.AuditRecordFields)
	if err != nil {
		return nil, err.Error()
	}
	out := []any{}
	for _, row := range keyed {
		row.Set("timestamp", bql.IsoOrNull(pyjson.Str(get(row, "timestamp"))))
		out = append(out, row)
	}
	return obj("history_id", id, "target", target, "user", spec.user, "since", since, "rows", out,
		"row_count", len(out), "truncated", cut || capped, "limits", auditLimits), ""
}
