package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The platform read of n4_clock_check: one bounded load of the platform services folder: the
// SystemService's timeZone and systemTime, and the NTP platform service when there is one (a type
// named NtpPlatformService...: Qnx, Linux, Win32 or Npsdk). The station's own values are read, never
// the help page's: the two help pages disagree on the default of Enabled.

// clockPlatform returns the time zone, the system time and the ntp object (nil without a service)
// and a note when the folder could not be read; err is only an error that fails the whole call.
func (t *Tools) clockPlatform(timeout int) (zone, systemTime, ntp any, note string, err error) {
	nodes, _, err := t.timedLoad(clockPlatformOrd, 3)
	if err != nil {
		section, err := t.sectionError(err)
		if err != nil {
			return nil, nil, nil, "", err
		}
		return nil, nil, nil, "the platform services could not be read (" + cellText(section, "error") + "): time_zone, system_time and ntp are null", nil
	}
	sys := box.Children(nodes, clockSystemName)
	zone, systemTime = clockSlotText(sys, "timeZone"), clockSlotText(sys, "systemTime")
	for _, name := range box.Children(nodes, "").Keys() {
		if typ, _ := lookup(box.Node(nodes, name), "t").(string); strings.Contains(typ, "NtpPlatformService") {
			d := t.withDefaults(nodes, []string{name})
			return zone, systemTime, ntpObject(d.nodes, name, typ), "", nil
		}
	}
	return zone, systemTime, nil, "", nil
}

// ntpObject is the NTP service's enabled, sync_at_boot (null where the type has no such slot) and
// time servers.
func ntpObject(nodes *pyjson.Object, name, typ string) *pyjson.Object {
	kids := box.Children(nodes, name)
	servers := []any{}
	for _, s := range box.Children(nodes, name+"/timeServers").Keys() {
		servers = append(servers, obj("name", s, "value", clockSlotText(box.Children(nodes, name+"/timeServers"), s)))
	}
	return obj("present", true, "name", name, "type", typ, "enabled", clockBoolSlot(kids, "enabled"),
		"sync_at_boot", clockBoolSlot(kids, "syncAtBoot"), "servers", servers)
}

// clockSlotText is a slot's value, else its display text, else nil.
func clockSlotText(kids *pyjson.Object, name string) any {
	n := box.Node(kids, name)
	if n == nil {
		return nil
	}
	for _, k := range []string{"v", "d"} {
		if v, ok := n.Get(k); ok && v != nil {
			return pyjson.Str(v)
		}
	}
	return nil
}

// clockBoolSlot is a boolean slot as true or false, nil when the station did not give it.
func clockBoolSlot(kids *pyjson.Object, name string) any {
	switch strings.ToLower(pyjson.Str(box.ChildValue(kids, name, ""))) {
	case "true":
		return true
	case "false":
		return false
	}
	return nil
}
