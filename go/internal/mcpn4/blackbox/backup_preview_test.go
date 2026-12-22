package blackbox

// n4_backup_preview (#1300): what the next online backup would contain, from the BackupService's own
// exclude lists and its "List Station Backup Files" spy entry, and why a file a caller expects is not
// in it. Read-only: the listing is a page read, never a link followed.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	bpRoute = "nav/localhost/station/Services/BackupService"
	bpFiles = "*.hdb;*.adb;*.lock;*backup*;console.*;config.bog.b*;config_backup*"
	bpDirs  = "file:^^history;file:^^alarm;file:^^webFileCache"
)

// bpPage is the BackupService spy page: its own properties, then the entry of the files it would take.
func bpPage(files ...string) boxstation.SpyPage {
	var b strings.Builder
	b.WriteString("<html><body><table><tr><th colspan='2'>BackupService</th></tr><tr><td>excludeFiles</td><td>x</td></tr></table>" +
		fmt.Sprintf("<hr><b>List Station Backup Files [%d]</b><pre>", len(files)))
	for _, f := range files {
		b.WriteString("  " + f + "\n")
	}
	return boxstation.SpyPage{Body: []byte(b.String() + "</pre></body></html>")}
}

// bpRig is a servlet rig with a BackupService (the four exclude slots as the station sends them,
// except offlineExcludeDirectories, which it leaves out) and the page listing files.
func bpRig(t *testing.T, page boxstation.SpyPage) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	svc := r.Add("2", "Services", "baja:Folder")
	bs := r.Add(svc.Handle, "BackupService", "backup:BackupService")
	for name, v := range map[string]string{"excludeFiles": bpFiles, "offlineExcludeFiles": "*.lock;*backup*;console.*;config.bog.b*;config_backup*"} {
		r.Set(bs.Handle, name, map[string]any{"nm": "p", "t": "baja:String", "v": v})
	}
	r.Set(bs.Handle, "excludeDirectories", map[string]any{"nm": "p", "t": "baja:OrdList", "v": bpDirs})
	shxServeSpy(sv, bpRoute, page)
	return r, sv
}

func bpPreview(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_backup_preview", args)
}

func bpThree() boxstation.SpyPage {
	return bpPage("file:^config.bog", "file:^px/Home.px", "file:^notes/readme.txt")
}

func TestBackupPreviewReturnsTheCountTheNamesAndTheExcludeListsAsFound(t *testing.T) {
	t.Parallel()
	r, _ := bpRig(t, bpThree())
	out := bpPreview(r, nil)
	l := out["listing"].(map[string]any)
	if l["status"] != "ok" || l["count"] != 3.0 || l["truncated"] != false || asJSONText(t, l["names"]) != `["file:^config.bog","file:^px/Home.px","file:^notes/readme.txt"]` {
		t.Errorf("listing = %v", l)
	}
	ex := out["exclude"].(map[string]any)
	if f := ex["files"].(map[string]any); f["value"] != bpFiles || len(f["patterns"].([]any)) != 7 {
		t.Errorf("exclude.files = %v", f)
	}
	if d := ex["directories"].(map[string]any); d["value"] != bpDirs || asJSONText(t, d["list"]) != `["file:^^alarm","file:^^history","file:^^webFileCache"]` &&
		asJSONText(t, d["list"]) != `["file:^^history","file:^^alarm","file:^^webFileCache"]` {
		t.Errorf("exclude.directories = %v", d)
	}
}

func TestBackupPreviewLeavesAnExcludeListTheStationDoesNotReturnNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := bpRig(t, bpThree())
	od := bpPreview(r, nil)["exclude"].(map[string]any)["offline_directories"].(map[string]any)
	if od["value"] != nil || od["note"] == nil {
		t.Errorf("offline_directories = %v", od)
	}
}

func TestBackupPreviewFlagsABackupNamedFileAndAFileTheCallerExpectsThatIsNotInTheList(t *testing.T) {
	t.Parallel()
	r, _ := bpRig(t, bpThree())
	out := bpPreview(r, Args{"expect_files": []any{"run-backup.json", "px/Home.px", "reports/missing.csv"}})
	byFile := map[string]map[string]any{}
	for _, f := range objects(out["expect"]) {
		byFile[f["file"].(string)] = f
	}
	if f := byFile["px/Home.px"]; f["status"] != "in_backup" {
		t.Errorf("px/Home.px = %v", f)
	}
	if f := byFile["run-backup.json"]; f["status"] != "not_in_backup" || f["flag"] != "backup_in_name" || !strings.Contains(f["why"].(string), "*backup*") {
		t.Errorf("run-backup.json = %v", f)
	}
	if f := byFile["reports/missing.csv"]; f["status"] != "not_in_backup" || f["flag"] != "not_in_list" {
		t.Errorf("reports/missing.csv = %v", f)
	}
	findings := objects(out["findings"])
	if len(findings) != 2 || findings[0]["file"] != "run-backup.json" || findings[1]["file"] != "reports/missing.csv" {
		t.Errorf("findings = %v", out["findings"])
	}
}

func TestBackupPreviewNamesTheRuleThatLeavesAFileOut(t *testing.T) {
	t.Parallel()
	r, _ := bpRig(t, bpThree())
	out := bpPreview(r, Args{"expect_files": []any{"history/Temp.hdb", "data/old.adb", "x.lock", "webFileCache/a.png", "console.txt"}})
	flags := map[string]string{}
	for _, f := range objects(out["expect"]) {
		flags[f["file"].(string)] = f["flag"].(string)
	}
	want := map[string]string{"history/Temp.hdb": "in_excluded_directory", "data/old.adb": "history_or_alarm_database_name", "x.lock": "excluded_by_pattern",
		"webFileCache/a.png": "in_excluded_directory", "console.txt": "excluded_by_pattern"}
	for file, flag := range want {
		if flags[file] != flag {
			t.Errorf("flag of %s = %q, want %q", file, flags[file], flag)
		}
	}
}

func TestBackupPreviewCapsTheNamesAtTopAndSaysWhatItCut(t *testing.T) {
	t.Parallel()
	files := make([]string, 60)
	for i := range files {
		files[i] = fmt.Sprintf("file:^data/f%02d.txt", i)
	}
	r, _ := bpRig(t, bpPage(files...))
	l := bpPreview(r, Args{"top": 5})["listing"].(map[string]any)
	if l["count"] != 60.0 || len(l["names"].([]any)) != 5 || l["truncated"] != true || l["truncated_note"] == nil {
		t.Errorf("listing = %v", l)
	}
}

func TestBackupPreviewWhenTheEntryIsALinkIsNotCheckedAndNeverFollowsItButStillGivesTheLists(t *testing.T) {
	t.Parallel()
	link := boxstation.SpyPage{Body: []byte("<html><body><a href='/ord?spy:/" + bpRoute + "/listFiles'>List Station Backup Files</a></body></html>")}
	r, sv := bpRig(t, link)
	out := bpPreview(r, nil)
	l := out["listing"].(map[string]any)
	if l["status"] != "not_checked" || !strings.Contains(l["reason"].(string), "link") {
		t.Errorf("listing = %v", l)
	}
	if ex := out["exclude"].(map[string]any)["files"].(map[string]any); ex["value"] != bpFiles {
		t.Errorf("exclude lists are not returned: %v", out["exclude"])
	}
	if reqs := shxSpyRequests(sv); len(reqs) != 1 {
		t.Errorf("a link was followed: %v", reqs)
	}
}

func TestBackupPreviewSaysItIsAPreviewOfTheServiceListsAndWhatNeverGoesIntoTheFile(t *testing.T) {
	t.Parallel()
	r, _ := bpRig(t, bpThree())
	out := bpPreview(r, nil)
	note, _ := out["note"].(string)
	for _, needle := range []string{"preview of the BackupService", "provisioning", "module jars", "machine key"} {
		if !strings.Contains(note, needle) {
			t.Errorf("note lacks %q: %s", needle, note)
		}
	}
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s", key)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
}

func TestBackupPreviewOnAStationWithoutABackupServiceIsNotChecked(t *testing.T) {
	t.Parallel()
	r, _ := servletRig(t, nil)
	out := bpPreview(r, nil)
	if out["status"] != "not_checked" || out["reason"] == nil {
		t.Errorf("reply = %v", out)
	}
}
