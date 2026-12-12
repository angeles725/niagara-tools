package readtools_test

// #1233: the station section of n4_commissioning_report answers last_backup and last_user_save from the
// audit history. A backup through the BackupService writes Invoked on the service's own path, with the
// lexicon text of the operation in the slot field (BBackupService.java:285-297); a save by a user is the
// action save on the station root (BStation.java:35). Matched by target, never by the slot text.

import (
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const (
	backupRow = "2026-11-13T10:00:00.000-06:00,Invoked,/Services/BackupService,Backup Station,,,admin\n"
	saveRow   = "2026-11-16T09:30:00.000-06:00,Invoked,/,save,,,operador\n"
)

// commServer is a station at 2026-11-16T11:00-06:00 whose audit history answers the backup read with
// backup and the save read with save (header only: no record), and whose Services hold a BackupService.
func commServer(t *testing.T, backup, save string, backupService bool) *readtoolstest.Server {
	t.Helper()
	saved := bql.Now
	bql.Now = func() time.Time { return time.Date(2026, 11, 16, 17, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { bql.Now = saved })
	s := readtoolstest.NewServer(readtoolstest.NewStation(), session.Config{})
	s.Connect(t)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "select count(*)", Body: "count(toString)\n1\n"},
		{Needle: "order by timestamp asc", Body: auditOldest},
		{Needle: "target like '/Services/BackupService'", Body: auditHeader + backup},
		{Needle: "slotName = 'save'", Body: auditHeader + save},
	}
	services := obj("", obj("h", "9", "t", "baja:Folder"), "UserService", obj("h", "10", "t", "baja:UserService"))
	if backupService {
		services.Set("BackupService", obj("h", "11", "t", "backup:BackupService"))
	}
	s.Station.Trees = map[string]*pyjson.Object{"station:|slot:/Services": services}
	return s
}

func stationCheck(t *testing.T, out *pyjson.Object, name string) *pyjson.Object {
	t.Helper()
	section, _ := field(out, "station").(*pyjson.Object)
	checks, _ := field(section, "checks").(*pyjson.Object)
	c, _ := field(checks, name).(*pyjson.Object)
	if c == nil {
		t.Fatalf("no check %s in %s", name, pyjson.Repr(out))
	}
	return c
}

func TestCommissioningAnswersLastBackupFromTheAuditHistory(t *testing.T) {
	s := commServer(t, backupRow, saveRow, true)
	c := stationCheck(t, callOK(t, s, "n4_commissioning_report", "sections", []any{"station"}), "last_backup")
	want := "{'timestamp': '2026-11-13T10:00:00.000-06:00', 'user': 'admin', 'operation_text': 'Backup Station'}"
	if got := pyjson.Repr(field(c, "last")); got != want || field(c, "count") != 0 || field(c, "not_checked") != nil {
		t.Errorf("last_backup = %s", pyjson.Repr(c))
	}
	if note := pyjson.Str(field(c, "note")); !strings.Contains(note, "logged-in user on a running station") ||
		!strings.Contains(note, "auto-save") {
		t.Errorf("note = %q", note)
	}
	// matched by target, not by the slot text
	if got := strings.Join(sent(s), "\n"); !strings.Contains(got, "where target like '/Services/BackupService' and operation = 'Invoked'") ||
		strings.Contains(got, "Backup Station") {
		t.Errorf("ORDs sent\n%s", got)
	}
}

func TestCommissioningMakesAnOldBackupAFindingOnlyWithBackupMaxAgeDays(t *testing.T) {
	s := commServer(t, backupRow, saveRow, true)
	args := []any{"sections", []any{"station"}, "backup_max_age_days", pyjson.IntLiteral("1")}
	c := stationCheck(t, callOK(t, s, "n4_commissioning_report", args...), "last_backup")
	items, _ := field(c, "items").([]any)
	if field(c, "count") != 1 || len(items) != 1 || !strings.Contains(pyjson.Repr(items[0]), "3 day(s) ago") ||
		!strings.Contains(pyjson.Repr(items[0]), "backup_max_age_days 1") {
		t.Errorf("last_backup = %s", pyjson.Repr(c))
	}
	args[3] = pyjson.IntLiteral("7") // within the age asked: information
	if c = stationCheck(t, callOK(t, s, "n4_commissioning_report", args...), "last_backup"); field(c, "count") != 0 {
		t.Errorf("a 3-day-old backup with 7 days allowed: %s", pyjson.Repr(c))
	}
}

func TestCommissioningSaysNoneInWindowWithTheOldestAuditRecord(t *testing.T) {
	s := commServer(t, "", saveRow, true)
	c := stationCheck(t, callOK(t, s, "n4_commissioning_report", "sections", []any{"station"}), "last_backup")
	if field(c, "last") != "none_in_window" || field(c, "oldest_audit_record") != "2026-11-10T08:00:00.000-06:00" || field(c, "count") != 0 {
		t.Errorf("without a record: %s", pyjson.Repr(c))
	}
	// with backup_max_age_days, none in the window is a finding
	c = stationCheck(t, callOK(t, s, "n4_commissioning_report", "sections", []any{"station"}, "backup_max_age_days", pyjson.IntLiteral("30")), "last_backup")
	if field(c, "count") != 1 || field(c, "last") != "none_in_window" {
		t.Errorf("with backup_max_age_days: %s", pyjson.Repr(c))
	}
}

func TestCommissioningAnswersTheLastUserSave(t *testing.T) {
	s := commServer(t, backupRow, saveRow, true)
	c := stationCheck(t, callOK(t, s, "n4_commissioning_report", "sections", []any{"station"}), "last_user_save")
	want := "{'timestamp': '2026-11-16T09:30:00.000-06:00', 'user': 'operador', 'operation_text': 'save'}"
	if field(c, "count") != 0 || pyjson.Repr(field(c, "last")) != want {
		t.Errorf("last_user_save = %s", pyjson.Repr(c))
	}
	if got := strings.Join(sent(s), "\n"); !strings.Contains(got, "where target like '/' and slotName = 'save' and operation = 'Invoked'") {
		t.Errorf("ORDs sent\n%s", got)
	}
	// never a finding, whatever backup_max_age_days says; none_in_window when no row
	s = commServer(t, backupRow, "", true)
	c = stationCheck(t, callOK(t, s, "n4_commissioning_report", "sections", []any{"station"}, "backup_max_age_days", pyjson.IntLiteral("1")), "last_user_save")
	if field(c, "last") != "none_in_window" || field(c, "count") != 0 {
		t.Errorf("last_user_save with no row = %s", pyjson.Repr(c))
	}
}

func TestCommissioningSaysNotCheckedWhenTheAuditHistoryCannotBeRead(t *testing.T) {
	s := commServer(t, backupRow, saveRow, true)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "AuditHistory", Code: 404}}
	out := callOK(t, s, "n4_commissioning_report", "sections", []any{"station"})
	for _, name := range []string{"last_backup", "last_user_save"} {
		c := stationCheck(t, out, name)
		if why := pyjson.Str(field(c, "not_checked")); !strings.Contains(why, "audit history") || !strings.Contains(why, "404") || field(c, "count") != nil {
			t.Errorf("%s = %s", name, pyjson.Repr(c))
		}
	}
}

func TestCommissioningSaysNotCheckedWhenThereIsNoBackupServiceToName(t *testing.T) {
	s := commServer(t, backupRow, saveRow, false)
	out := callOK(t, s, "n4_commissioning_report", "sections", []any{"station"})
	if why := pyjson.Str(field(stationCheck(t, out, "last_backup"), "not_checked")); !strings.Contains(why, "BackupService") {
		t.Errorf("last_backup = %s", pyjson.Repr(stationCheck(t, out, "last_backup")))
	}
	if c := stationCheck(t, out, "last_user_save"); field(c, "count") != 0 { // the save read needs no service
		t.Errorf("last_user_save = %s", pyjson.Repr(c))
	}
}

// unsaved_changes stays not_checked, and a scope below the station skips every check, the audit ones too.
func TestCommissioningKeepsUnsavedChangesNotCheckedAndSkipsBelowTheStation(t *testing.T) {
	s := commServer(t, backupRow, saveRow, true)
	out := callOK(t, s, "n4_commissioning_report", "sections", []any{"station"})
	if why := pyjson.Str(field(stationCheck(t, out, "unsaved_changes"), "not_checked")); !strings.Contains(why, "n4_save_station") {
		t.Errorf("unsaved_changes = %s", pyjson.Repr(stationCheck(t, out, "unsaved_changes")))
	}
	before := len(sent(s))
	out = callOK(t, s, "n4_commissioning_report", "scope", "station:|slot:/Plant", "sections", []any{"station"})
	for _, name := range []string{"last_backup", "last_user_save"} {
		if field(stationCheck(t, out, name), "skipped") == nil {
			t.Errorf("%s not skipped below the station", name)
		}
	}
	if len(sent(s)) != before {
		t.Errorf("a scope below the station read the audit history: %v", sent(s)[before:])
	}
}
