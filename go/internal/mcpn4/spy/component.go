package spy

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// NavRoute is the spy route to the component tree of the local station: the nav root, the local
// host and the station space (block 1484 section 1484.4). A component's own spy page is NavRoute
// plus its slot path, each name slot-escaped.
const NavRoute = "nav/localhost/station"

// SlotEscape is name as the platform's slot escape writes it: a letter first, then letters, digits
// and '_' stay, any other character is $xx (lowercase hex of the code, below 256) or $uxxxx (the
// UTF-16 units above), so a space is $20 and a $ is $24.
func SlotEscape(name string) string {
	var b strings.Builder
	for i, r := range name {
		switch {
		case r < 128 && (r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '_' || r >= '0' && r <= '9' && i > 0):
			b.WriteRune(r)
		case r < 256:
			fmt.Fprintf(&b, "$%02x", r)
		default:
			for _, u := range utf16.Encode([]rune{r}) {
				fmt.Fprintf(&b, "$u%04x", u)
			}
		}
	}
	return b.String()
}

// RouteOf is the route to the page of the component whose slot names are names, below the
// station (none: the station itself).
func RouteOf(names []string) string {
	segs := []string{NavRoute}
	for _, n := range names {
		segs = append(segs, SlotEscape(n))
	}
	return strings.Join(segs, "/")
}

// ComponentRoute is the route to the spy page of the component at the absolute slot path
// component ("/Drivers/NetworkA/Device 1"; "/" is the station) and its slot names. A path that
// does not start with '/', holds an empty segment or a control character, is not valid UTF-8, or
// holds a CSRF token (as written or once escaped) is an error: nothing is sent for it.
func ComponentRoute(component string) (string, []string, error) {
	bad := func(why string) error {
		return fmt.Errorf("refusing component %q: %s; give an absolute slot path such as \"/Drivers/NetworkA/Device1\"",
			withoutToken(strings.ToValidUTF8(component, "?")), why)
	}
	switch {
	case !strings.HasPrefix(component, "/"):
		return "", nil, bad("it does not start with '/'")
	case !utf8.ValidString(component):
		return "", nil, bad("it is not valid UTF-8")
	case strings.ContainsFunc(component, func(r rune) bool { return r < 32 || r == 127 || r >= 0x80 && r < 0xa0 }):
		return "", nil, bad("it holds a control character")
	case hasToken(component):
		return "", nil, refuseAction(component, component, RuleToken, "rule "+RuleToken+": a name holding "+tokenMarker+" (the CSRF token of an action link) changes the station")
	case len(component) > MaxPathLen:
		return "", nil, bad(fmt.Sprintf("longer than %d bytes", MaxPathLen))
	}
	var names []string
	if component != "/" {
		names = strings.Split(component[1:], "/")
	}
	for _, n := range names {
		if n == "" {
			return "", nil, bad("it holds an empty segment")
		}
	}
	route := RouteOf(names)
	if hasToken(route) {
		return "", nil, refuseAction(route, route, RuleToken, "rule "+RuleToken+": a name that escapes to "+tokenMarker+" (the CSRF token of an action link) changes the station")
	}
	return route, names, nil
}
