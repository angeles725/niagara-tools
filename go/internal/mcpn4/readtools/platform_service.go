package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The SystemService items of the platform section (#1189), all from the one slot load of the
// system section: service_type, host_class, faults, filesystems, watchdog and auto_save, each
// null with a *_note when it cannot be read, never a guess. The load leaves out a frozen
// property at its default, so each slot not in it is taken from the type contract (the declared
// default); a slot neither loaded nor declared is a slot this service does not have.

// platformService sets the items and returns the host class (hostController, hostSupervisor, or
// "" when the slots do not tell) and the warnings. service is nil when the load failed.
func (t *Tools) platformService(service *pyjson.Object, out *pyjson.Object) (string, []string) {
	if service == nil {
		why := fmt.Sprintf(noServiceNote, "no slot load")
		for _, key := range []string{"service_type", "host_class", "faults", "filesystems", "watchdog", "auto_save"} {
			setItem(out, key, nil, why)
		}
		return "", nil
	}
	v := t.newServiceView(service)
	if v.serviceTyp == "" {
		setItem(out, "service_type", nil, noTypeNote)
	} else {
		out.Set("service_type", v.serviceTyp)
	}
	faults, class, note, warnings := v.faults()
	if class == "" {
		setItem(out, "host_class", nil, note)
	} else {
		out.Set("host_class", class)
	}
	setItem(out, "faults", faults, note)
	fs, fsNote, fsWarn := v.filesystems(class)
	setItem(out, "filesystems", fs, fsNote)
	warnings = append(warnings, fsWarn...)
	wd, wdWarn := v.watchdog()
	out.Set("watchdog", wd)
	as, asWarn := v.autoSave()
	out.Set("auto_save", as)
	return class, append(append(warnings, wdWarn...), asWarn...)
}

// faults is the faults item: each flag the service has with its value and the slots that measure
// it and hold its threshold, and the flags it does not have as absent. A service with no flag
// slot at all, its contract read, is not applicable (a Supervisor). The note says what the type
// registry could not tell; class is "" when nothing tells it.
func (v *serviceView) faults() (item any, class, note string, warnings []string) {
	var flags []any
	absent := []any{}
	for _, f := range controllerFlags {
		if !v.has(f.name) {
			absent = append(absent, f.name)
			continue
		}
		entry, warn := v.flag(f)
		flags = append(flags, entry)
		warnings = append(warnings, warn...)
	}
	switch {
	case len(flags) == 0 && v.contract:
		return obj("applicable", false, "note", faultsNA), hostSupervisor, "", nil
	case len(flags) == 0:
		return nil, "", fmt.Sprintf(noFlagsNoRead, v.registry), nil
	}
	obj1 := obj("applicable", true, "flags", flags, "source", serviceSource)
	if v.contract {
		obj1.Set("absent", absent)
	} else {
		note = fmt.Sprintf(flagsNoRegistry, v.registry)
	}
	return obj1, hostController, note, warnings
}

// flag is one fault flag: {name, value, measured, threshold, note?} and the warning when it is true.
func (v *serviceView) flag(f controllerFlag) (*pyjson.Object, []string) {
	value, note := v.value(f.name)
	entry := obj("name", f.name, "value", value)
	var notes []string
	if note != "" {
		notes = append(notes, note)
	}
	var shown []string
	for _, group := range []struct {
		key   string
		slots []string
	}{{"measured", f.measured}, {"threshold", f.limited}} {
		if len(group.slots) == 0 {
			continue
		}
		slots := pyjson.NewObject()
		for _, name := range group.slots {
			n, why := v.number(name)
			slots.Set(name, n)
			if n != nil {
				shown = append(shown, fmt.Sprintf("%s %v", name, n))
			} else if why != "" {
				notes = append(notes, why)
			}
		}
		entry.Set(group.key, slots)
	}
	if len(f.limited) == 0 {
		notes = append(notes, thresholdNone)
	}
	if len(notes) > 0 {
		entry.Set("note", strings.Join(notes, "; "))
	}
	if value == true {
		return entry, []string{fmt.Sprintf(flagWarning, f.name, strings.Join(shown, ", "))}
	}
	return entry, nil
}
