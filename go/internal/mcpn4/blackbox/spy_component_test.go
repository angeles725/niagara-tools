package blackbox

// n4_spy_page component (#1278): the route to one component's own spy page, built from its slot
// path. The escape of a name (a space is $20) is provisional until the lab step settles whether a
// station reads the percent-escaped $ before the slot unescape.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const spyNav = "nav/localhost/station"

func shxComponentRig(t *testing.T, pages ...string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxSpyRig(t)
	for _, p := range pages {
		body := "<html><body><table><tr><td>" + p + "</td></tr></table></body></html>"
		if p == spyNav+"/Drivers" {
			body = "<html><body><ul><li><a href='/ord?spy:/" + spyNav + "/Drivers/NetworkA'>NetworkA</a></li></ul></body></html>"
		}
		shxServeSpy(sv, p, boxstation.SpyPage{Body: []byte(body)})
	}
	return r, sv
}

func TestSpyPageComponentBuildsTheRouteAndReadsThatPage(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t, spyNav+"/Drivers/NetworkA", spyNav+"/Drivers/NetworkA/Device$201")
	out := r.Srv.OK("n4_spy_page", Args{"component": "/Drivers/NetworkA"})
	if out["status"] != "ok" || out["path"] != spyNav+"/Drivers/NetworkA" || out["component"] != "/Drivers/NetworkA" {
		t.Errorf("out = %v", out)
	}
	out = r.Srv.OK("n4_spy_page", Args{"component": "/Drivers/NetworkA/Device 1"})
	if out["status"] != "ok" || out["path"] != spyNav+"/Drivers/NetworkA/Device$201" {
		t.Errorf("out = %v", out)
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/" + spyNav + "/Drivers/NetworkA",
		"/ord?spy:/" + spyNav + "/Drivers/NetworkA/Device%24201"})
}

func TestSpyPageComponentIsRefusedBeforeAnyRequest(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t)
	before := getCount(sv)
	for name, in := range map[string]Args{
		"no leading slash":   {"component": "Drivers/NetworkA"},
		"empty segment":      {"component": "/Drivers//NetworkA"},
		"trailing slash":     {"component": "/Drivers/"},
		"empty component":    {"component": ""},
		"token by escape":    {"component": "/Drivers/x?token=y"},
		"token as written":   {"component": "/Drivers/x$3ftoken$3dy"},
		"path and component": {"component": "/Drivers", "path": "metrics"},
	} {
		text := r.Srv.Err("n4_spy_page", in)
		if !strings.Contains(text, "component") && !strings.Contains(text, "refusing spy path") {
			t.Errorf("%s: %q", name, text)
		}
		if strings.Contains(text, "token=y") {
			t.Errorf("%s: the refusal echoes the token: %q", name, text)
		}
	}
	if got := shxSpyRequests(sv); len(got) != 0 || getCount(sv) != before {
		t.Errorf("a refused component reached the station: %q", got)
	}
}

func TestSpyPageComponentUnknownLastSegmentNamesItWithOneExtraRead(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t, spyNav+"/Drivers")
	out := r.Srv.OK("n4_spy_page", Args{"component": "/Drivers/Missing"})
	if out["status"] != "not_found" || out["missing_segment"] != "Missing" || out["found_component"] != "/Drivers" ||
		out["path"] != spyNav+"/Drivers/Missing" {
		t.Errorf("out = %v", out)
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/" + spyNav + "/Drivers/Missing", "/ord?spy:/" + spyNav + "/Drivers"})
}

func TestSpyPageComponentUnknownIntermediateSegmentWalksUpOneNameAtATime(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t, spyNav+"/Drivers")
	out := r.Srv.OK("n4_spy_page", Args{"component": "/Drivers/Nope/Device 1/points"})
	if out["status"] != "not_found" || out["missing_segment"] != "Nope" || out["found_component"] != "/Drivers" {
		t.Errorf("out = %v", out)
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{
		"/ord?spy:/" + spyNav + "/Drivers/Nope/Device%24201/points", "/ord?spy:/" + spyNav + "/Drivers/Nope/Device%24201",
		"/ord?spy:/" + spyNav + "/Drivers/Nope", "/ord?spy:/" + spyNav + "/Drivers"})
}

func TestSpyPageComponentWithNothingFoundBelowTheStationNamesTheFirstSegment(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t)
	out := r.Srv.OK("n4_spy_page", Args{"component": "/Drivers/Net"})
	if out["status"] != "not_found" || out["missing_segment"] != nil || out["found_component"] != nil || out["note"] == nil {
		t.Errorf("out = %v", out)
	}
	if got := shxSpyRequests(sv); len(got) != 3 {
		t.Errorf("requests = %q (the page, its parent, the station root)", got)
	}
}

func TestSpyPageComponentWalkStopsAtAPageItCannotRead(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t)
	shxServeSpy(sv, spyNav+"/Drivers", boxstation.SpyPage{Status: 403})
	out := r.Srv.OK("n4_spy_page", Args{"component": "/Drivers/Net"})
	if out["status"] != "not_found" || out["missing_segment"] != nil {
		t.Errorf("out = %v", out)
	}
	if got := shxSpyRequests(sv); len(got) != 2 {
		t.Errorf("requests = %q", got)
	}
}

func TestSpyPagePathStillWorksAndIsNotWalked(t *testing.T) {
	t.Parallel()
	r, sv := shxComponentRig(t)
	out := r.Srv.OK("n4_spy_page", Args{"path": spyNav + "/Drivers/Missing"})
	if out["status"] != "not_found" || out["component"] != nil || out["missing_segment"] != nil {
		t.Errorf("out = %v", out)
	}
	if !reflect.DeepEqual(len(shxSpyRequests(sv)), 1) {
		t.Errorf("requests = %q", shxSpyRequests(sv))
	}
}
