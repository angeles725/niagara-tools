package readtools

import (
	"fmt"
	"math"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// last_backup and last_user_save of the station section (#1233), answered from the audit history through
// the read of n4_read_audit. A backup or a restore through the BackupService writes Invoked on the
// service's own path, with the lexicon text of the operation in the slot field, and only when a user name
// is known (backup-rt BBackupService.java:285-297); a save by a user is the action save on the station
// root, and auto-save and a console save leave no record (BStation.java:35, :63-65, :72-74). The audit
// history cannot prove that a backup exists: it says when the last one made that way was, and says plainly
// when none is in the window (it keeps 500 records by default and rolls).

const (
	backupServiceType = "backup:BackupService"
	noneInWindow      = "none_in_window"
	stationRootTarget = "/"

	noteAuditBackup = "only backups and saves made by a logged-in user on a running station are recorded in the audit history " +
		"(it keeps 500 records by default and rolls): auto-save, a backup taken with the station stopped and a copy pulled " +
		"through the platform are not, and a record shows that the operation was invoked, not that a file exists"
	whyNoBackupService = "no component of type " + backupServiceType + " was found below Services, so the audit target of a backup is unknown"
	whyNoServicesLoad  = "the Services load failed, so the path of the BackupService is unknown"
	whyAuditRead       = "the audit history could not be read"
	factBackupOld      = "the last backup through the BackupService was at %s (%d day(s) ago), older than backup_max_age_days %d"
	factBackupNone     = "no backup through the BackupService in the audit window (oldest audit record %s), backup_max_age_days %d given"
	whyBackupTime      = "the audit record of the last backup has no readable timestamp (%v)"
)

// backupServiceName is the path below Services of the BackupService in the loaded Services ("" when none).
func (r *commRun) backupServiceName() string {
	for _, p := range r.services.Keys() {
		if p != "" && level(p) <= 2 && nodeType(r.services, p) == backupServiceType {
			return p
		}
	}
	return ""
}

// auditLatest is the newest Invoked audit row for the filter, or the oldest audit timestamp when there is none.
type auditLatest struct {
	row    *pyjson.Object // timestamp, user, operation_text; nil when none
	oldest any            // the oldest audit record, when there is no row
}

// latestAudit reads the newest audit record of filter (two GETs through n4_read_audit's own code). A read
// that failed leaves the check not checked with the reason; only an authentication failure is an error.
func (r *commRun) latestAudit(c *commCheck, filter *pyjson.Object) (*auditLatest, error) {
	filter.Set("operation", "Invoked")
	filter.Set("limit", pyjson.IntLiteral("1"))
	filter.Set("timeout_s", pyjson.IntLiteral(strconv.Itoa(r.timeout)))
	r.requests++
	out, err := r.t.auditRead(filter)
	if err != nil {
		var ferr error
		c.why, ferr = r.failure(whyAuditRead, err)
		return nil, ferr
	}
	r.requests++
	if rows := auditList(out); len(rows) > 0 {
		row, _ := rows[0].(*pyjson.Object)
		return &auditLatest{row: obj("timestamp", lookup(row, "timestamp"), "user", lookup(row, "user"),
			"operation_text", lookup(row, "slot"))}, nil
	}
	oldest := any(nil)
	if w, ok := lookup(out, "window").(*pyjson.Object); ok {
		oldest = lookup(w, "oldest_record")
	}
	return &auditLatest{oldest: oldest}, nil
}

// lastBackup answers last_backup: the newest Invoked record on the BackupService.
func (r *commRun) lastBackup(c *commCheck) error {
	if r.services == nil {
		c.why = whyNoServicesLoad
		return nil
	}
	rel := r.backupServiceName()
	if rel == "" {
		c.why = whyNoBackupService
		return nil
	}
	hit, err := r.latestAudit(c, obj("target_glob", absPath(servicesOrd, rel)))
	if hit == nil {
		return err
	}
	c.extra = r.lastExtra(hit)
	days := r.backupDays
	if days == 0 { // information only
		c.info = noteAuditBackup
		return nil
	}
	c.extra = append(c.extra, "note", noteAuditBackup, "backup_max_age_days", days)
	where, name := absSlot(servicesOrd, rel), lastSegment(rel)
	switch {
	case hit.row == nil:
		c.add(where, name,
			fmt.Sprintf(factBackupNone, oldestText(hit.oldest), days))
	default:
		at, ok := bql.ParseAbsTime(pyjson.Str(lookup(hit.row, "timestamp")))
		if !ok {
			c.why, c.extra, c.items, c.count = fmt.Sprintf(whyBackupTime, lookup(hit.row, "timestamp")), nil, nil, 0
			return nil
		}
		age := int(math.Floor(bql.Now().Sub(at).Hours() / 24))
		if bql.Now().Sub(at).Hours() > float64(days)*24 {
			c.add(where, name,
				fmt.Sprintf(factBackupOld, pyjson.Str(lookup(hit.row, "timestamp")), age, days))
		}
	}
	return nil
}

// lastUserSave answers last_user_save: the newest Invoked save on the station root; information only.
func (r *commRun) lastUserSave(c *commCheck) error {
	hit, err := r.latestAudit(c, obj("target_glob", stationRootTarget, "slot", "save"))
	if hit == nil {
		return err
	}
	c.extra = r.lastExtra(hit)
	c.info = noteAuditBackup
	return nil
}

// lastExtra is the extra keys of a check that ran: the record, or none_in_window with the oldest audit record.
func (r *commRun) lastExtra(hit *auditLatest) []any {
	if hit.row != nil {
		return []any{"last", hit.row}
	}
	return []any{"last", noneInWindow, "oldest_audit_record", hit.oldest}
}

func oldestText(v any) string {
	if v == nil {
		return "unknown"
	}
	return pyjson.Str(v)
}
