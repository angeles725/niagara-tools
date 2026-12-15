package readtools

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The audit_trail section (#1198), only for the whole station: the audit service and its security source
// (on, present), the size of the trail, each user's password aging and auto logoff, and the station
// policy. It runs the code of n4_audit_trail_health, n4_users_audit and n4_security_policy and adds no
// query; a read that failed leaves its checks not checked with the reason, never clean. Read-only: no
// plan, no token, and the three reads are not journaled on their own.

// auditTrailSection is the audit_trail section.
func (r *commRun) auditTrailSection() (*commSection, error) {
	s := r.section("audit_trail")
	names := append(append(append([]string{}, auditTrailChecks...), auditUserChecks...), auditPolicyCheck)
	for _, name := range names {
		s.check(name)
	}
	if r.slot != "/" {
		for _, name := range names {
			s.check(name).skipped = skipNotStation
		}
		return s, nil
	}
	s.extra = []any{"unverified", strs(auditUnverified), "unverified_note", auditUnverifiedNote, "reads_note", auditReadsNote}
	if err := r.auditTrailReads(s); err != nil {
		return nil, err
	}
	if err := r.auditUserReads(s); err != nil {
		return nil, err
	}
	return s, r.auditPolicyRead(s.check(auditPolicyCheck))
}

// auditTrail is the reply of n4_audit_trail_health by source name, and its findings.
type auditTrail struct {
	sources  map[string]*pyjson.Object
	findings []*pyjson.Object
}

// finding is the first finding of source whose name is one of kinds.
func (a *auditTrail) finding(source string, kinds ...string) *pyjson.Object {
	for _, f := range a.findings {
		if lookup(f, "source") == source && slices.Contains(kinds, pyjson.Str(lookup(f, "finding"))) {
			return f
		}
	}
	return nil
}

// present is whether the source answered a component: known is false when its read failed.
func (a *auditTrail) present(source string) (present, known bool) {
	present, known = get(a.sources[source], "present").(bool)
	return present, known
}

// why is the note of a source whose read failed.
func (a *auditTrail) why(source string) string {
	if note, _ := get(a.sources[source], "note").(string); note != "" {
		return note
	}
	return fmt.Sprintf(whyAuditUnread, source)
}

// auditTrailReads runs n4_audit_trail_health once and answers the three trail checks from its reply.
func (r *commRun) auditTrailReads(s *commSection) error {
	out, rows, err := r.t.auditTrailRead(obj("timeout_s", pyjson.IntLiteral(strconv.Itoa(r.timeout))))
	if err != nil {
		why, err := r.failure(whyAuditTrail, err)
		s.notChecked(why, auditTrailChecks...)
		return err
	}
	r.rows += rows
	trail := &auditTrail{sources: map[string]*pyjson.Object{}}
	for _, v := range lookup(out, "sources").([]any) {
		item := v.(*pyjson.Object)
		trail.sources[pyjson.Str(lookup(item, "source"))] = item
	}
	for _, v := range lookup(out, "findings").([]any) {
		trail.findings = append(trail.findings, v.(*pyjson.Object))
	}
	trail.service(s.check(auditTrailChecks[0]))
	trail.security(s.check(auditTrailChecks[1]))
	trail.capacity(s.check(auditTrailChecks[2]))
	return nil
}

// service answers audit_service_absent_or_disabled: no AuditHistoryService, or one that is disabled.
func (a *auditTrail) service(c *commCheck) {
	present, known := a.present(trailSpecs[0].name)
	switch {
	case !known:
		c.why = a.why(trailSpecs[0].name)
	case present && get(a.sources[trailSpecs[0].name], "enabled") == nil:
		c.why = fmt.Sprintf(whyAuditEnabled, trailSpecs[0].name)
	default:
		if f := a.finding(trailSpecs[0].name, "service_absent", "source_disabled"); f != nil {
			fact := pyjson.Str(lookup(f, "detail"))
			if !present {
				fact += fmt.Sprintf(factAuditNotRead, trailSpecs[0].typ)
			}
			c.add(a.path(trailSpecs[0].name), trailSpecs[0].name, fact)
		}
	}
}

// security answers security_source_disabled: the SecurityAuditHistorySource absent or disabled. With no
// service the source (its child) is not judged.
func (a *auditTrail) security(c *commCheck) {
	name := trailSpecs[1].name
	if present, known := a.present(trailSpecs[0].name); known && !present {
		c.why = whyAuditNoSvc
		return
	}
	present, known := a.present(name)
	switch {
	case !known:
		c.why = a.why(name)
	case present && get(a.sources[name], "enabled") == nil:
		c.why = fmt.Sprintf(whyAuditEnabled, name)
	default:
		if f := a.finding(name, "source_absent", "source_disabled"); f != nil {
			c.add(a.path(name), name, pyjson.Str(lookup(f, "detail")))
		}
	}
}

// path is the slot path the source answered ("" for a source that answered no component).
func (a *auditTrail) path(source string) string {
	p, _ := get(a.sources[source], "slot_path").(string)
	return p
}
