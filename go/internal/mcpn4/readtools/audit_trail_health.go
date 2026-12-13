package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_audit_trail_health (#1192): is the audit trail on, how much does it keep, and was it cut.
// Read-only: one BQL read of each source (AuditHistoryService and its SecurityAuditHistorySource:
// enabled, capacity, full policy, last record), then for each history a count and its newest
// records (audit_trail_health_records.go). Findings report configuration and records, never a
// verdict on any rule.

// trailCfg is what the read of one source answered; read is false when the read failed.
type trailCfg struct {
	read    bool
	present bool
	path    string
	enabled any
	cap     bql.Capacity
	capOK   bool
	policy  string
	last    any
	note    string
}

// trailRun is one call: its findings so far.
type trailRun struct {
	t        *Tools
	timeout  int
	gap      time.Duration
	station  string
	findings []any
	lists    map[string][]*pyjson.Object
	notes    []any
	ms       int
	rows     int
}

// AuditTrailHealth is n4_audit_trail_health.
func (t *Tools) AuditTrailHealth(args *pyjson.Object) (*pyjson.Object, error) {
	out, rows, err := t.auditTrailRead(args)
	if err != nil {
		return nil, err
	}
	t.recordRead("n4_audit_trail_health", "", args, rows)
	return out, nil
}

// auditTrailRead is the read of n4_audit_trail_health and the records it read; it records nothing, so
// that n4_commissioning_report runs it inside its own read.
func (t *Tools) auditTrailRead(args *pyjson.Object) (*pyjson.Object, int, error) {
	span := strArg(args, "gap_threshold", trailDefault)
	gap, ok := bql.ParseSpan(span)
	if !ok {
		return nil, 0, toolError(trailBadSpan, pyjson.StrRepr(span))
	}
	r := &trailRun{t: t, timeout: intArg(args, "timeout_s", 60), gap: gap, station: t.Ctx.Session.StationName,
		lists: map[string][]*pyjson.Object{}}
	sources, serviceAbsent := []any{}, false
	for _, spec := range trailSpecs {
		cfg, err := r.readConfig(spec)
		if err != nil {
			return nil, 0, err
		}
		item := obj("source", spec.name, "slot_path", nilIfEmpty(cfg.path), "present", nil, "enabled", cfg.enabled,
			"capacity", nil, "full_policy", nilIfEmpty(cfg.policy), "last_record_timestamp", cfg.last)
		if cfg.read {
			item.Set("present", cfg.present)
		}
		if cfg.capOK {
			item.Set("capacity", capacityObj(cfg.cap))
		}
		if cfg.note != "" {
			item.Set("note", cfg.note)
		}
		skip := serviceAbsent && !spec.service
		if !skip {
			r.configFindings(spec, cfg)
		}
		if cfg.read && cfg.present && !skip {
			hist, err := r.readHistory(spec, cfg)
			if err != nil {
				return nil, 0, err
			}
			item.Set("history", hist)
		}
		serviceAbsent = serviceAbsent || spec.service && cfg.read && !cfg.present
		sources = append(sources, item)
	}
	return r.reply(span, sources), r.rows, nil
}

// capacityObj is a capacity as the reply shows it.
func capacityObj(c bql.Capacity) *pyjson.Object {
	by := map[int]string{bql.CapacityUnlimited: "unlimited", bql.CapacityRecords: "records", bql.CapacityBytes: "bytes"}[c.RestrictBy]
	return obj("restrict_by", by, "max", int(c.Max))
}

// readConfig reads the settings of one source; a failed read leaves them null with a note.
func (r *trailRun) readConfig(spec trailSpec) (trailCfg, error) {
	cfg := trailCfg{}
	columns, raw, _, ms, err := r.t.query(trailBase, trailConfigQuery+spec.typ, 10, r.timeout)
	r.ms += ms
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, trailConfigFields)
	}
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return cfg, fatal
		}
		cfg.note = fmt.Sprintf(trailReadFailed, spec.name, lookup(section, "error"))
		return cfg, nil
	}
	cfg.read = true
	if len(rows) == 0 {
		return cfg, nil
	}
	row := rows[0]
	cfg.present, cfg.path, cfg.enabled = true, cellText(row, "path"), enabledCell(cellText(row, "enabled"))
	var notes []string
	if c, ok := bql.ParseCapacity(cellText(row, "capacity")); ok {
		cfg.cap, cfg.capOK = c, true
	} else {
		notes = append(notes, fmt.Sprintf(trailCellUnread, "capacity", cellText(row, "capacity")))
	}
	switch p := strings.TrimSpace(cellText(row, "policy")); p {
	case "roll", "stop":
		cfg.policy = p
	default:
		notes = append(notes, fmt.Sprintf(trailCellUnread, "full policy", p))
	}
	cfg.last = bql.IsoOrNull(strings.TrimSpace(cellText(row, "last")))
	if len(rows) > 1 {
		notes = append(notes, fmt.Sprintf("%d components answered; the first is read", len(rows)))
	}
	cfg.note = strings.Join(notes, "; ")
	return cfg, nil
}

// configFindings adds the findings of one source's settings.
func (r *trailRun) configFindings(spec trailSpec, cfg trailCfg) {
	add := func(finding, detail string) {
		r.findings = append(r.findings, obj("source", spec.name, "finding", finding, "detail", detail))
	}
	switch {
	case !cfg.read:
	case !cfg.present && spec.service:
		add("service_absent", fmt.Sprintf(trailAbsent, spec.name))
	case !cfg.present:
		add("source_absent", fmt.Sprintf(trailSourceAbsent, spec.name))
	case cfg.enabled == false && spec.service:
		add("source_disabled", trailDisabledAudit)
	case cfg.enabled == false:
		add("source_disabled", trailDisabledSecurity)
	}
	if cfg.capOK && cfg.cap.RestrictBy == bql.CapacityRecords && cfg.cap.Max == trailDefaultCapacity && cfg.policy == "roll" {
		add("default_capacity", trailDefaultDetail)
	}
}
