package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Whether each service serves the certificate it was asked to serve (#1215). A service whose alias is
// missing or broken falls back to the default certificate and stores what it asked for and what it got in its
// serverCertificateHealth slot (fox-rt sys/BFoxService.java:252, :965-974), so a station can serve another
// certificate than the one configured and nobody sees it. One slot load of each of the FoxService and the
// WebService (the latter only if it carries the same slot); the child slots read are requested, returned and
// status of serverCertificateHealth, whose names were not run on a station: a slot the station does not
// return is null with a note, never a guess.

var servedServices = []string{"FoxService", "WebService"}

const (
	servedOrd        = "station:|slot:/Services/"
	servedSlot       = "serverCertificateHealth"
	servedUnread     = "%s could not be read (%v)"
	servedNoSlot     = "%s has no %s slot"
	servedMissing    = "%s: the station did not return %s"
	servedMismatch   = "%s asked for certificate %q and serves %q instead"
	servedMismatchSt = "%s asked for certificate %q and serves %q instead (status %s)"
)

// platformServed is the served item (a list, null when no service answered), its note and the warnings;
// err is only an error that fails the whole call.
func (t *Tools) platformServed() (any, string, []string, error) {
	items, notes, warnings := []any{}, []string{}, []string{}
	for _, name := range servedServices {
		nodes, _, err := t.timedLoad(servedOrd+name, 2)
		if err != nil {
			section, fatal := t.sectionError(err)
			if fatal != nil {
				return nil, "", nil, fatal
			}
			notes = append(notes, fmt.Sprintf(servedUnread, name, lookup(section, "error")))
			continue
		}
		if box.Node(nodes, servedSlot) == nil {
			notes = append(notes, fmt.Sprintf(servedNoSlot, name, servedSlot))
			continue
		}
		item := obj("service", name)
		for _, slot := range []string{"requested", "returned", "status"} {
			v := textOrNull(nodeText(nodes, servedSlot+"/"+slot))
			item.Set(slot, v)
			if v == nil {
				notes = append(notes, fmt.Sprintf(servedMissing, name, slot))
			}
		}
		items = append(items, item)
		warnings = append(warnings, servedWarning(item)...)
	}
	if len(items) == 0 {
		return nil, strings.Join(notes, "; "), warnings, nil
	}
	return items, strings.Join(notes, "; "), warnings, nil
}

// servedWarning is the warning of a service that asked for one certificate and serves another.
func servedWarning(item *pyjson.Object) []string {
	requested, okR := lookup(item, "requested").(string)
	returned, okT := lookup(item, "returned").(string)
	if !okR || !okT || requested == returned {
		return nil
	}
	if status, ok := lookup(item, "status").(string); ok {
		return []string{fmt.Sprintf(servedMismatchSt, lookup(item, "service"), requested, returned, status)}
	}
	return []string{fmt.Sprintf(servedMismatch, lookup(item, "service"), requested, returned)}
}
