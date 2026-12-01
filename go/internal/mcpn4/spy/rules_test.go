package spy

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// censusPages are the state-changing pages of a 4.14 station, one row per page of the census:
// the plain path and the rule group that must refuse it.
var censusPages = []struct{ path, group string }{
	{"util/gc", "util"},
	{"util/forceThreadDump", "util"},
	{"sysManagers/engineManager/resetHogs", "engineManager"},
	{"sysManagers/engineManager/resetPeakScanTime", "engineManager"},
	{"logSetup/OFF", "logSetup"},
	{"logSetup/SEVERE", "logSetup"},
	{"logSetup/WARNING", "logSetup"},
	{"logSetup/INFO", "logSetup"},
	{"logSetup/CONFIG", "logSetup"},
	{"logSetup/FINE", "logSetup"},
	{"logSetup/FINER", "logSetup"},
	{"logSetup/FINEST", "logSetup"},
	{"logSetup/ALL", "logSetup"},
	{"logSetup/DEFAULT", "logSetup"},
	{"logSetup/FINE-box", "logSetup"},
	{"logSetup/DEFAULT-sys.alarm", "logSetup"},
	{"sysManagers/networkInterfaceManager/refresh", "networkInterfaceManager"},
	{"sysManagers/schemaManager/clear", "schemaManager"},
	{"sysManagers/diagnosticManager/resetAll", "diagnosticManager"},
	{"sysManagers/diagnosticManager/pause", "diagnosticManager"},
	{"sysManagers/diagnosticManager/reset", "diagnosticManager"},
	{"sysManagers/diagnosticManager/ignore", "diagnosticManager"},
	{"sysManagers/scheduleManager/anyChild", "scheduleManager"},
	{"sysManagers/orionSessionManager/anyChild", "orionSessionManager"},
	{"sysManagers/orionCursorManager/anyChild", "orionCursorManager"},
	{"niagaraNetwork/reachableStations/anyChild", "reachableStations"},
	{"webFileCache/someCache/clearCache", "webFileCache"},
	{"unauthenticatedCache/clearCache", "unauthenticatedCache"},
	{"webDevSetup/save", "webDevSetup"},
	{"webDevSetup/enableAll", "webDevSetup"},
	{"webDevSetup/disableAll", "webDevSetup"},
	{"webDevSetup/enable-anyFeature", "webDevSetup"},
	{"webDevSetup/disable-anyFeature", "webDevSetup"},
}

// tokenSuffixes are the spellings of the token a station writes into an action's link name.
var tokenSuffixes = []string{"$3ftoken$3dFIXTURE-TOKEN-VALUE", "$3ftoken$3d", "$3FTOKEN$3D1", "$3fToKeN$3dx"}

func TestCleanPathRefusesEveryPageOfTheCensusByRule(t *testing.T) {
	for _, c := range censusPages {
		for _, in := range []string{c.path, strings.ToUpper(c.path), "/" + c.path + "/"} {
			got, err := CleanPath(in)
			var pe *PathError
			if !errors.As(err, &pe) || got != "" || pe.Rule != RuleAction || pe.Name != strings.Trim(in, "/") {
				t.Errorf("CleanPath(%q) = %q, %v; want the %s rule", in, got, err, RuleAction)
				continue
			}
			for _, want := range []string{"refusing spy path", RuleAction, "(" + c.group + ")", "this tool only reads", "not an action"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("CleanPath(%q) error %q lacks %q", in, err, want)
				}
			}
		}
	}
}

func TestCleanPathRefusesATokenedNameWhereverItSitsAndNeverEchoesTheToken(t *testing.T) {
	for _, c := range censusPages {
		for _, suffix := range tokenSuffixes {
			for _, in := range []string{c.path + suffix, "nav/localhost/station/" + c.path + suffix, "metrics" + suffix,
				strings.ToUpper(c.path) + suffix} {
				got, err := CleanPath(in)
				var pe *PathError
				if !errors.As(err, &pe) || got != "" || pe.Rule != RuleToken {
					t.Errorf("CleanPath(%q) = %q, %v; want the %s rule", in, got, err, RuleToken)
					continue
				}
				if strings.Contains(pe.Name, "$3") || strings.Contains(strings.ToLower(err.Error()), "fixture-token") ||
					strings.Contains(err.Error(), "1\"") || strings.Contains(err.Error(), "=x") {
					t.Errorf("CleanPath(%q): the token value is in name %q or error %q", in, pe.Name, err)
				}
				for _, want := range []string{RuleToken, tokenMarker, "not an action"} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("CleanPath(%q) error %q lacks %q", in, err, want)
					}
				}
			}
		}
	}
	if _, err := CleanPath("UTIL/GC$3FTOKEN$3D1"); err == nil {
		t.Error("UTIL/GC$3FTOKEN$3D1 was not refused")
	}
}

func TestCleanPathStillReadsWhatIsNotAStateChange(t *testing.T) {
	for _, in := range []string{
		"", "metrics", "util", "util/JMX Info", "util/gcStats", "util/gc/more", "gc",
		"sysManagers", "sysManagers/engineManager", "sysManagers/engineManager/hogs", "sysManagers/engineManager/resetHogs/x",
		"sysManagers/networkInterfaceManager", "sysManagers/schemaManager", "sysManagers/diagnosticManager",
		"sysManagers/scheduleManager", "sysManagers/registryManager/types/control:NumericWritable",
		"logSetup", "logSetup/FINE-", "logSetup/VERBOSE", "logSetup/FINE/x", "logSetup/DEFAULTS",
		"niagaraNetwork", "niagaraNetwork/reachableStations", "webFileCache", "webFileCache/someCache",
		"webFileCache/someCache/stats", "unauthenticatedCache", "webDevSetup", "webDevSetup/status", "webDevSetup/enable-",
		"nav/localhost/station/Reset", "nav/localhost/station/Save", "nav/localhost/station/clear",
		"nav/localhost/util/gc", "nav/sysManagers/engineManager/resetHogs", "nav/webDevSetup/enable-x",
		"a/$3f", "a/token", "a/$3ftoken", "a/$3dtoken$3f",
	} {
		want := strings.Trim(in, "/")
		if got, err := CleanPath(in); err != nil || got != want {
			t.Errorf("CleanPath(%q) = %q, %v; want it read", in, got, err)
		}
	}
}

func TestIsURLPathRefusesTheCensusAndTokenedNames(t *testing.T) {
	for _, c := range censusPages {
		for _, in := range []string{c.path, c.path + "$3ftoken$3dx"} {
			if IsURLPath(URLPath(in)) {
				t.Errorf("IsURLPath(URLPath(%q)) = true", in)
			}
		}
	}
	if !IsURLPath(URLPath("sysManagers/engineManager/hogs")) {
		t.Error("a read page is not a URL path")
	}
}

func TestParseRefusesTokenedAndActionLinksByRuleAndNeverReturnsTheToken(t *testing.T) {
	p := shxParse(t, shxFixture(t, "util-4.14.html"), 0)
	if !reflect.DeepEqual(p.Links, []Link{{"JMX Info", "util/JMX Info"}}) {
		t.Errorf("links = %+v", p.Links)
	}
	want := []RefusedLink{{"util/gc", RuleToken}, {"util/forceThreadDump", RuleToken}}
	if !reflect.DeepEqual(p.LinksRefused, want) || p.LinksSkipped != 2 || len(p.Actions) != 0 {
		t.Errorf("refused %+v, skipped %d, actions %q", p.LinksRefused, p.LinksSkipped, p.Actions)
	}
	if got := strings.Join(append([]string{p.Text, p.Title}, p.Actions...), "|"); strings.Contains(got, "FIXTURE-TOKEN") {
		t.Errorf("the token is in the page: %q", got)
	}
	for _, r := range p.LinksRefused {
		if strings.Contains(r.Path, "FIXTURE-TOKEN") || strings.Contains(r.Path, "$3f") {
			t.Errorf("refused link %+v carries the token", r)
		}
	}
}

func TestParseRefusesEveryCensusLinkOnceAndKeepsTheReadOnes(t *testing.T) {
	var b strings.Builder
	for _, c := range censusPages {
		b.WriteString("<a href='/ord?spy:/" + c.path + "'>a</a><a href='/ord?spy:/" + c.path + "$3ftoken$3dTOKENX'>b</a>")
		b.WriteString("<a href='/ord?spy:/" + c.path + "$3ftoken$3dTOKENX'>again</a>") // repeated: named once
	}
	b.WriteString("<a href='/ord?spy:/sysManagers/engineManager/hogs'>read</a><a href='/ord?spy:/sysManagers/engineManager'>read</a>")
	p := shxParse(t, b.String(), 0)
	if !reflect.DeepEqual(p.Links, []Link{{"read", "sysManagers/engineManager/hogs"}, {"read", "sysManagers/engineManager"}}) {
		t.Errorf("links = %+v", p.Links)
	}
	if len(p.LinksRefused) != 2*len(censusPages) || p.LinksSkipped != 3*len(censusPages) {
		t.Errorf("%d refused, %d skipped", len(p.LinksRefused), p.LinksSkipped)
	}
	for _, r := range p.LinksRefused {
		if strings.Contains(r.Path, "TOKENX") || strings.Contains(r.Path, "$3") || (r.Rule != RuleToken && r.Rule != RuleAction) {
			t.Errorf("refused link %+v", r)
		}
	}
}

func TestParseKeepsThe415PostFormsAsTheyWere(t *testing.T) {
	p := shxParse(t, shxFixture(t, "util.html"), 0)
	if !reflect.DeepEqual(p.Actions, []string{"util/gc", "util/forceThreadDump"}) || len(p.LinksRefused) != 0 || p.LinksSkipped != 0 ||
		!reflect.DeepEqual(p.Links, []Link{{"JMX Info", "util/JMX Info"}}) {
		t.Errorf("page = %+v", p)
	}
}

func TestParseNamesAFormActionWithoutItsTokenedSuffix(t *testing.T) {
	p := shxParse(t, `<form method=post action='/ord?spy:/util/gc$3ftoken$3dTOKENX'></form>`, 0)
	if !reflect.DeepEqual(p.Actions, []string{"util/gc"}) {
		t.Errorf("actions = %q", p.Actions)
	}
}
