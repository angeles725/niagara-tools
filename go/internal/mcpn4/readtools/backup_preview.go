package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_backup_preview (#1300): what the next online backup would contain. An online backup leaves out a
// long list of files by name and folder (histories, alarms, lock files, console output, auto-save copies,
// the web file cache, and any file whose name contains "backup"); nobody sees the result until a restore.
// The BackupService's own spy page lists the files it would take after its exclude lists ("List Station
// Backup Files [N]", BBackupService.spy, 4.14.0.162). Read-only: one load of Services (the four exclude
// slots), one read of that page as a page, never a link followed; no backup, no save, no action invoked.

const (
	backupTypeSuffix  = "BackupService"
	backupDefaultTop  = 50
	backupMaxExpected = 100
)

const backupNote = "a preview of the BackupService's lists, not of what a given backup caller (provisioning, BACnet, the browser) does; " +
	"module jars, the OS and the machine key are never in the file; a station folder's size and a file the station holds but no list " +
	"mentions are not read (no station read lists a folder), so only a file you name in expect_files is explained"

// backupSlots are the four exclude slots: the key of the reply, the slot, the separator of its list.
var backupSlots = [][2]string{{"files", "excludeFiles"}, {"directories", "excludeDirectories"},
	{"offline_files", "offlineExcludeFiles"}, {"offline_directories", "offlineExcludeDirectories"}}

// BackupPreview is n4_backup_preview.
func (t *Tools) BackupPreview(args *pyjson.Object) (*pyjson.Object, error) {
	timeout, top := intArg(args, "timeout_s", 60), intArg(args, "top", backupDefaultTop)
	expect, err := backupExpected(args)
	if err != nil {
		return nil, err
	}
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(servicesOrd, 2, box.LoadOptions{})
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, fatal
		}
		return obj("status", notChecked, "reason", "the Services folder could not be loaded: "+pyjson.Str(lookup(section, "error"))), nil
	}
	name := ""
	for _, n := range box.Children(nodes, "").Keys() {
		if strings.HasSuffix(nodeType(nodes, n), backupTypeSuffix) {
			name = n
			break
		}
	}
	if name == "" {
		return obj("status", notChecked, "reason", "no BackupService is under "+servicesOrd), nil
	}
	view := t.newServiceView(subtree(nodes, name))
	rules, exclude := backupRules(view)
	listing, lines, err := t.backupListing(name, top, timeout)
	if err != nil {
		return nil, err
	}
	out := obj("status", spyOK, "service_ord", servicesOrd+"/"+name, "exclude", exclude, "listing", listing)
	checked := backupExplain(expect, lines, lookup(listing, "status") == spyOK && lookup(listing, "complete") == true, rules)
	out.Set("expect", checked.all)
	out.Set("findings", checked.findings)
	out.Set("note", backupNote)
	t.recordRead("n4_backup_preview", "", args, len(lines))
	return out, nil
}

// backupExpected is the expect_files argument: up to backupMaxExpected non-empty names or paths.
func backupExpected(args *pyjson.Object) ([]string, error) {
	var out []string
	list, _ := lookupArg(args, "expect_files").([]any)
	for _, v := range list {
		s, _ := v.(string)
		if strings.TrimSpace(s) == "" {
			return nil, toolError("expect_files holds an empty or non-text entry: give file names or station-relative paths")
		}
		out = append(out, strings.TrimSpace(s))
	}
	if len(out) > backupMaxExpected {
		return nil, toolError("expect_files holds %d entries, at most %d", len(out), backupMaxExpected)
	}
	return out, nil
}

func lookupArg(args *pyjson.Object, key string) any { v, _ := args.Get(key); return v }
