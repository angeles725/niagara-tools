package readtools

import (
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/license"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_restore_facts (#1301): the station-side facts a restore of a backup file is checked against, in one
// object. A backup .dist records the exact OS, architecture, runtime, brand and every module, and the
// installer refuses a target that does not meet each of them. The facts come from the reads of three
// tools and no read of its own: the SystemService load n4_station_health makes (hostId, model, osName,
// niagaraVersion, javaVmVersion), the module manager page n4_station_runtime reads, and the licence
// manager page n4_license_info reads (not its sysInfo, SystemService clock or file reads). Read-only; the
// object has no timing or clock, so two calls on an unchanged station are identical.

const restoreNote = "these are the facts the station session can read: the facts of a backup file are in its manifest, and this tool " +
	"does not compare them, so the comparison is the reader's. The target's platform may differ in what the station cannot see (the " +
	"platform's own OS, architecture and parts, which the platform daemon holds and the station session does not reach). It does not " +
	"decide whether a restore is allowed."

// restoreHost lists the host facts: the key, the SystemService slot that gives it ("" when no read does) and the note of a fact with no source.
var restoreHost = [][3]string{
	{"host_id", "hostId", ""},
	{"model", "model", ""},
	{"os_name", "osName", ""},
	{"os_version", "", "the SystemService has no OS version slot; the platform's own view holds it, and the station session does not reach the platform daemon"},
	{"architecture", "", "no station read returns the architecture; the platform's own view holds it"},
	{"niagara_version", "niagaraVersion", ""},
	{"nre_version", "", "no station read returns the NRE version; the platform's own view holds it"},
	{"java_vm_version", "javaVmVersion", ""},
}

// RestoreFacts is n4_restore_facts.
func (t *Tools) RestoreFacts(args *pyjson.Object) (*pyjson.Object, error) {
	timeout := intArg(args, "timeout_s", 60)
	host, err := t.restoreHost()
	if err != nil {
		return nil, err
	}
	modules, err := t.restoreModules(timeout)
	if err != nil {
		return nil, err
	}
	licence, err := t.restoreLicence(timeout)
	if err != nil {
		return nil, err
	}
	t.recordRead("n4_restore_facts", "", args, 0)
	return obj("host", host, "modules", modules, "licence", licence, "note", restoreNote), nil
}

// restoreHost is the host group from one SystemService load; a fact the load does not give is null with a note.
func (t *Tools) restoreHost() (*pyjson.Object, error) {
	slots := pyjson.NewObject()
	nodes, _, err := t.timedLoad(systemServiceOrd, systemLoadDepth)
	reason := ""
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, fatal
		}
		reason = "the SystemService could not be loaded: " + pyjson.Str(lookup(section, "error"))
	} else if err := systemSlotsFrom(nodes, slots, systemSlots); err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, fatal
		}
		reason = "the SystemService could not be read: " + pyjson.Str(lookup(section, "error"))
	}
	out := pyjson.NewObject()
	for _, h := range restoreHost {
		key, slot, why := h[0], h[1], h[2]
		if v, ok := slots.Get(slot); ok && slot != "" && v != nil && v != "" {
			out.Set(key, v)
			continue
		}
		out.Set(key, nil)
		switch {
		case why != "":
		case reason != "":
			why = reason
		default:
			why = "the SystemService did not return the slot " + slot
		}
		out.Set(key+"_note", why)
	}
	return out, nil
}

// restoreModules is every loaded module part with its version, sorted by name, vendor and version.
func (t *Tools) restoreModules(timeout int) (*pyjson.Object, error) {
	section, parts, known, err := t.runtimeLoaded(timeout, 1<<30)
	if err != nil {
		return nil, err
	}
	if !known && len(parts) == 0 {
		out := obj("status", lookup(section, "status"), "list", nil)
		for _, k := range []string{"http_status", "hint", "note"} {
			if v, ok := section.Get(k); ok {
				out.Set(k, v)
			}
		}
		return out, nil
	}
	sort.SliceStable(parts, func(i, j int) bool {
		a, b := parts[i], parts[j]
		if a.name != b.name {
			return a.name < b.name
		}
		if a.vendor != b.vendor {
			return a.vendor < b.vendor
		}
		return a.version < b.version
	})
	list := make([]any, 0, len(parts))
	for _, p := range parts {
		list = append(list, obj("name", p.name, "vendor", p.vendor, "version", p.version))
	}
	out := obj("status", spyOK, "count", len(parts), "list", list)
	if note, ok := section.Get("note"); ok {
		out.Set("note", note)
	}
	if !known {
		out.Set("complete", false)
	}
	return out, nil
}

// restoreLicence is the host id, kind, brand and nearest expiry the licence manager page states.
func (t *Tools) restoreLicence(timeout int) (*pyjson.Object, error) {
	reply, info, notes, err := t.licenseRead(timeout)
	if err != nil {
		return nil, err
	}
	if info == nil {
		return obj("status", lookup(reply, "status"), "host_id", nil, "license_kind", nil, "brand", nil, "nearest_expiry", nil,
			"note", "the licence manager page was not read ("+pyjson.Str(lookup(reply, "status"))+"): "+licenseNoPageOther), nil
	}
	brand, _, _ := info.Identity()
	out := obj("status", spyOK, "host_id", stated(info.HostID), "license_kind", stated(info.LicenseKind), "brand", stated(brand), "nearest_expiry", nil)
	if d, _, ok := license.Nearest(info.Dated()); ok {
		out.Set("nearest_expiry", obj("kind", d.Kind, "name", d.Name, "expires", d.Expires))
	}
	if len(notes) > 0 {
		out.Set("note", strings.Join(notes, "; "))
	}
	return out, nil
}
