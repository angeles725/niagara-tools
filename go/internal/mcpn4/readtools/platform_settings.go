package readtools

import (
	"fmt"
	"math"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// setting sets key in item to the slot's value, or null with key_note saying why not.
func setting(item *pyjson.Object, key string, value any, note string) {
	item.Set(key, value)
	if value == nil {
		item.Set(key+"_note", note)
	}
}

// watchdog is {policy, timeout_ms}: the engine watchdog policy (logOnly, terminate, reboot) and its
// timeout in ms; a warning when the policy is logOnly (a hung engine is logged, never stopped).
func (v *serviceView) watchdog() (*pyjson.Object, []string) {
	item := pyjson.NewObject()
	policy, note := v.value(watchdogPolicy)
	setting(item, "policy", policy, note)
	timeout, note := v.number(watchdogTimeout)
	setting(item, "timeout_ms", timeout, note)
	item.Set("source", serviceSource)
	if p, ok := policy.(string); ok && strings.EqualFold(strings.ReplaceAll(p, " ", ""), "logOnly") {
		return item, []string{watchdogWarning}
	}
	return item, nil
}

// autoSave is {enabled, frequency_ms, backup_count}; a warning when auto-save is off.
func (v *serviceView) autoSave() (*pyjson.Object, []string) {
	item := pyjson.NewObject()
	enabled, note := v.value(autoSaveEnabled)
	setting(item, "enabled", enabled, note)
	every, note := v.number(autoSaveEvery)
	setting(item, "frequency_ms", every, note)
	backups, note := v.number(autoSaveBackups)
	setting(item, "backup_count", backups, note)
	item.Set("source", serviceSource)
	if enabled == false {
		return item, []string{autoSaveWarning}
	}
	return item, nil
}

// filesystems are the entries of filesystemAttributes: {name, total_kb, free_kb, used_percent,
// free_percent, note?}, a warning for each under 10 % free (the controller default of
// minFreeDiskPercentage; said so on a Supervisor, which has no threshold). Null with a note when
// the service has no such slot or the load holds no entry.
func (v *serviceView) filesystems(class string) (any, string, []string) {
	vector := box.Node(v.nodes, filesystemsSlot)
	if vector == nil {
		_, why := v.value(filesystemsSlot)
		return nil, fmt.Sprintf(fsNoVector, why), nil
	}
	var list []any
	var warnings []string
	for _, key := range box.Children(v.nodes, filesystemsSlot).Keys() {
		if !v.isFilesystem(filesystemsSlot + "/" + key) {
			continue // displayNames and any other child that is no filesystem entry
		}
		entry, warn := v.filesystem(filesystemsSlot+"/"+key, class)
		list = append(list, entry)
		warnings = append(warnings, warn...)
	}
	if len(list) == 0 {
		return nil, fsNoEntries, nil
	}
	return list, "", warnings
}

// isFilesystem says whether a child of filesystemAttributes is a filesystem entry: its own type is
// the entry type, or it carries a totalSpace or freeSpace slot. The vector holds other children
// (displayNames); they are judged by what they are, never by their name.
func (v *serviceView) isFilesystem(path string) bool {
	return nodeType(v.nodes, path) == fsEntryType || box.Node(v.nodes, path+"/"+fsTotalSlot) != nil ||
		box.Node(v.nodes, path+"/"+fsFreeSlot) != nil
}

func (v *serviceView) filesystem(key, class string) (*pyjson.Object, []string) {
	name := bql.UnescapeSlot(key[strings.LastIndex(key, "/")+1:])
	total, free := v.space(key, fsTotalSlot), v.space(key, fsFreeSlot)
	entry := obj("name", name, "total_kb", total, "free_kb", free, "used_percent", nil, "free_percent", nil)
	var notes []string
	for i, n := range []any{total, free} {
		if n == nil {
			notes = append(notes, fmt.Sprintf(fsNotRead, name, []string{fsTotalSlot, fsFreeSlot}[i]))
		}
	}
	var warnings []string
	t, tok := total.(int64)
	f, fok := free.(int64)
	if tok && fok && t > 0 && f <= t {
		pct := math.Round(float64(f)/float64(t)*1000) / 10
		entry.Set("free_percent", pct)
		entry.Set("used_percent", math.Round((100-pct)*10)/10)
		if pct < minFreeFSPercent {
			suffix := ""
			if class == hostSupervisor {
				suffix = fsSupervisorNote
			}
			warnings = append(warnings, fmt.Sprintf(fsWarning, name, fmt.Sprintf("%.1f%%", pct), f, t, suffix))
		}
	}
	if len(notes) > 0 {
		entry.Set("note", strings.Join(notes, "; "))
	}
	return entry, warnings
}

// space is a filesystem entry's totalSpace or freeSpace in KB: nil when the slot is not in the
// load (its default is -1, not read) or is -1.
func (v *serviceView) space(key, slot string) any {
	if box.Node(v.nodes, key+"/"+slot) == nil {
		return nil
	}
	n, _ := v.number(key + "/" + slot)
	if i, ok := n.(int64); ok && i >= 0 {
		return i
	}
	return nil
}
