package readtools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The users side of the audit_trail section: the flags password_never_expires and auto_logoff_off that
// n4_users_audit puts on each user. A user whose aging or sessions could not be read is counted in
// not_read and never taken for clean.

// auditUserReads runs n4_users_audit once and answers the two user checks from its reply.
func (r *commRun) auditUserReads(s *commSection) error {
	out, rows, err := r.t.usersAuditRead(pyjson.NewObject())
	if err != nil {
		why, err := r.failure(whyAuditUsers, err)
		s.notChecked(why, auditUserChecks...)
		return err
	}
	r.rows += rows
	users, _ := lookup(out, "users").([]any)
	checks := []struct{ flag, read, fact, label, notePrefix string }{
		{flagNeverExpires, "password_aging", factNeverExpires, "password aging", "password aging unavailable"},
		{flagLogoffOff, "sessions", factLogoffOff, "auto logoff", "auto logoff unavailable"},
	}
	for i, spec := range checks {
		c, unread := s.check(auditUserChecks[i]), 0
		for _, v := range users {
			user := v.(*pyjson.Object)
			name := pyjson.Str(lookup(user, "user"))
			switch flags, _ := lookup(user, "flags").([]any); {
			case lookup(user, spec.read) == nil:
				unread++
			case slices.Contains(anyStrings(flags), spec.flag):
				fact := spec.fact
				if lookup(user, "enabled") == false {
					fact += factAccountOff
				}
				c.add(absSlot(userServiceOrd, name), bql.UnescapeSlot(name), fact)
			}
		}
		if unread > 0 && unread == len(users) {
			c.why, c.count, c.items = auditNote(out, spec.notePrefix, fmt.Sprintf(whyAuditUserNone, spec.label, len(users))), 0, nil
			continue
		}
		c.extra = []any{"users", len(users)}
		if unread > 0 {
			c.extra = append(c.extra, "not_read", unread)
		}
		if lookup(out, "truncated") == true {
			c.extra = append(c.extra, "truncated", true, "truncated_note", noteAuditTruncated)
		}
	}
	return nil
}

// auditNote is the first note of the reply that starts with prefix, else fallback.
func auditNote(out *pyjson.Object, prefix, fallback string) string {
	notes, _ := lookup(out, "notes").([]any)
	for _, n := range notes {
		if text, _ := n.(string); strings.HasPrefix(text, prefix) {
			return text
		}
	}
	return fallback
}

// anyStrings are the strings of list.
func anyStrings(list []any) []string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// auditPolicyRead runs n4_security_policy once and answers policy_not_default: the lock-out switched off
// and each strength minimum below its type default, listed as information (c.note), never as findings.
func (r *commRun) auditPolicyRead(c *commCheck) error {
	out, rows, err := r.t.securityPolicyRead()
	if err != nil {
		var ferr error
		c.why, ferr = r.failure(whyAuditPolicy, err)
		return ferr
	}
	r.rows += rows
	unread, judged := []any{}, 0
	if svc, _ := lookup(out, "user_service").(*pyjson.Object); svc == nil {
		unread = append(unread, "UserService")
	} else {
		judged++
		settings, _ := lookup(svc, "settings").(*pyjson.Object)
		switch lookup(policyEntry(settings, "lockOutEnabled"), "value") {
		case false:
			c.add(absSlot(userServiceOrd, ""), "UserService", factLockOutOff)
		case nil:
			unread = append(unread, "UserService.lockOutEnabled")
		}
	}
	schemes, _ := lookup(out, "authentication_schemes").([]any)
	for _, v := range schemes {
		scheme := v.(*pyjson.Object)
		name := pyjson.Str(lookup(scheme, "scheme"))
		conf, _ := lookup(scheme, "password_configuration").(*pyjson.Object)
		if conf == nil {
			unread = append(unread, name)
			continue
		}
		judged++
		r.auditStrength(c, name, conf, &unread)
	}
	if len(schemes) == 0 {
		unread = append(unread, "authenticationSchemes")
	}
	if judged == 0 {
		c.why = fmt.Sprintf(whyAuditPolicyNo, auditNote(out, "", whyAuditPolicy))
		return nil
	}
	c.note = auditPolicyNote
	if len(unread) > 0 {
		c.extra = []any{"not_read", unread}
	}
	return nil
}

// policyEntry is the {value, default, is_default} entry of slot in settings (nil when settings has none).
func policyEntry(settings *pyjson.Object, slot string) *pyjson.Object {
	e, _ := get(settings, slot).(*pyjson.Object)
	return e
}

// auditStrength lists in c each strength minimum of the scheme's password configuration conf that is
// below its type default; a minimum the station gave no usable value for is named in unread.
func (r *commRun) auditStrength(c *commCheck, scheme string, conf *pyjson.Object, unread *[]any) {
	settings, _ := lookup(conf, "settings").(*pyjson.Object)
	for _, slot := range auditStrengthMinimums {
		e := policyEntry(settings, slot)
		value, vok := lookup(e, "value").(int64)
		def, dok := lookup(e, "default").(int64)
		switch {
		case !vok || !dok:
			*unread = append(*unread, scheme+"."+slot)
		case value < def:
			c.add(absSlot(pyjson.Str(lookup(conf, "ord")), ""), scheme, fmt.Sprintf(factLoweredPolicy, slot, value, def))
		}
	}
}
