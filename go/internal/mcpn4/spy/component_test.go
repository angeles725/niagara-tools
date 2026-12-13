package spy

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestSlotEscapeEscapesWhatASlotNameMayNotHold(t *testing.T) {
	for name, want := range map[string]string{"NetworkA": "NetworkA", "Device 1": "Device$201", "a_b9": "a_b9", "1st": "$31st",
		"a$b": "a$24b", "x?token=y": "x$3ftoken$3dy", "..": "$2e$2e", "café": "caf$e9", "a€b": "a$u20acb"} {
		if got := SlotEscape(name); got != want {
			t.Errorf("SlotEscape(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestComponentRouteBuildsTheNavPathOfTheSlotPath(t *testing.T) {
	for component, want := range map[string]string{"/": "nav/localhost/station", "/Drivers": "nav/localhost/station/Drivers",
		"/Drivers/NetworkA":          "nav/localhost/station/Drivers/NetworkA",
		"/Drivers/NetworkA/Device 1": "nav/localhost/station/Drivers/NetworkA/Device$201"} {
		route, names, err := ComponentRoute(component)
		if err != nil || route != want || strings.Join(names, "/") != strings.Trim(component, "/") {
			t.Errorf("ComponentRoute(%q) = %q, %v, %v; want %q", component, route, names, err, want)
		}
		if _, cerr := CleanPath(route); cerr != nil {
			t.Errorf("the route of %q does not pass the path rule: %v", component, cerr)
		}
	}
}

func TestComponentRouteRefusesWhatIsNotAnAbsoluteSlotPath(t *testing.T) {
	for _, bad := range []string{"", "Drivers/NetworkA", "/Drivers//NetworkA", "/Drivers/", "//", "/Drivers/\n", "/a\u0000b", "/\xff"} {
		if _, _, err := ComponentRoute(bad); err == nil {
			t.Errorf("ComponentRoute(%q) passed", bad)
		}
	}
}

func TestComponentRouteRefusesATokenBeforeAndAfterTheEscape(t *testing.T) {
	for _, bad := range []string{"/Drivers/x?token=y", "/Drivers/x$3ftoken$3dy", "/Drivers/X$3FTOKEN$3DY"} {
		_, _, err := ComponentRoute(bad)
		var pe *PathError
		if !errors.As(err, &pe) || pe.Rule != RuleToken {
			t.Errorf("ComponentRoute(%q): err = %v", bad, err)
		}
		if err != nil && strings.Contains(strings.ToLower(err.Error()), "token=y") {
			t.Errorf("the refusal echoes the token value: %v", err)
		}
	}
}

func TestRouteOfBuildsTheRouteOfTheFirstNames(t *testing.T) {
	names := []string{"Drivers", "Net A", "D"}
	got := []string{RouteOf(names), RouteOf(names[:2]), RouteOf(nil)}
	want := []string{"nav/localhost/station/Drivers/Net$20A/D", "nav/localhost/station/Drivers/Net$20A", "nav/localhost/station"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}
