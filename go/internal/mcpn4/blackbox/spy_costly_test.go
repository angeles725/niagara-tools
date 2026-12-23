package blackbox

// n4_spy_page kinds (#1277): a link to a page that costs the station is tagged costly, a call on
// one needs allow_costly, and the reply says which layout of actions the station version has.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const costlyLinksPage = "<html><body><ul>" +
	"<li><a href='/ord?spy:/sysManagers/engineManager/hogs'>hogs</a></li>" +
	"<li><a href='/ord?spy:/platform%20diagnostics/flash%20disk%20free'>flash disk free</a></li>" +
	"<li><a href='/ord?spy:/localHistory/Trend1'>Trend1</a></li>" +
	"<li><a href='/ord?spy:/console/console.txt'>console.txt</a></li>" +
	"<li><a href='/ord?spy:/niagaraNetwork/stations/Other/pointsClient'>pointsClient</a></li>" +
	"<li><a href='/ord?spy:/niagaraNetwork/stations/Other/pointsServer'>pointsServer</a></li>" +
	"<li><a href='/ord?spy:/metrics'>metrics</a></li>" +
	"<li><a href='/ord?spy:/localHistory'>localHistory</a></li>" +
	"<li><a href='/ord?spy:/sysManagers/engineManager/asyncQueue'>asyncQueue</a></li>" +
	"</ul></body></html>"

func TestSpyPageTagsEachLinkCostlyOrPage(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	shxServeSpy(sv, "menu", boxstation.SpyPage{Body: []byte(costlyLinksPage)})
	kinds := map[string]any{}
	for _, l := range objects(r.Srv.OK("n4_spy_page", Args{"path": "menu"})["links"]) {
		kinds[l["path"].(string)] = l["kind"]
	}
	want := map[string]any{"sysManagers/engineManager/hogs": "costly", "platform diagnostics/flash disk free": "costly",
		"localHistory/Trend1": "costly", "console/console.txt": "costly", "niagaraNetwork/stations/Other/pointsClient": "costly",
		"niagaraNetwork/stations/Other/pointsServer": "costly", "metrics": "page", "localHistory": "page",
		"sysManagers/engineManager/asyncQueue": "page"}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("kinds = %v", kinds)
	}
}

func TestSpyPageOnACostlyPageNeedsAllowCostlyAndSendsNothingWithout(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	for _, path := range []string{"sysManagers/engineManager/hogs", "platform diagnostics/flash disk usage", "localHistory/Trend1",
		"console/console.txt", "niagaraNetwork/stations/Other/pointsClient", "niagaraNetwork/stations/Other/pointsServer"} {
		shxServeSpy(sv, path, boxstation.SpyPage{Body: []byte("<html><body><table><tr><td>x</td></tr></table></body></html>")})
		before := getCount(sv)
		out := r.Srv.OK("n4_spy_page", Args{"path": path})
		reason, _ := out["reason"].(string)
		if out["status"] != "not_fetched" || out["kind"] != "costly" || out["path"] != path || !strings.Contains(reason, "allow_costly") {
			t.Errorf("%s: out = %v", path, out)
		}
		if _, has := out["tables"]; has || getCount(sv) != before {
			t.Errorf("%s: a refused costly page was read (%d GETs, were %d): %v", path, getCount(sv), before, out)
		}
		if out = r.Srv.OK("n4_spy_page", Args{"path": path, "allow_costly": true}); out["status"] != "ok" || out["row_count"] != 1.0 {
			t.Errorf("%s with allow_costly: %v", path, out)
		}
	}
	if got := shxSpyRequests(sv); len(got) != 6 {
		t.Errorf("requests = %q", got)
	}
}

func TestSpyPageFetchesACheapPageWithoutTheFlag(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	shxServeSpy(sv, "sysManagers/engineManager/asyncQueue", boxstation.SpyPage{Body: []byte("<html><body>q</body></html>")})
	for _, path := range []string{"metrics", "sysManagers/engineManager/asyncQueue", "localHistory"} {
		shxServeSpy(sv, "localHistory", boxstation.SpyPage{Body: []byte("<html><body>q</body></html>")})
		if out := r.Srv.OK("n4_spy_page", Args{"path": path}); out["status"] != "ok" {
			t.Errorf("%s: %v", path, out)
		}
	}
}

func TestSpyPageNotesTheActionLayoutOfTheStationVersion(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	shxServeSpy(sv, "util", boxstation.SpyPage{Body: shxSpyFixture(t, "util-4.14.html")})
	out := r.Srv.OK("n4_spy_page", Args{"path": "util"})
	note, _ := out["note"].(string)
	if !reflect.DeepEqual(out["actions"], []any{}) || out["links_refused"] == nil || !strings.HasPrefix(note, "4.14") ||
		!strings.Contains(note, "links_refused") {
		t.Errorf("4.14 page: actions %v, refused %v, note %q", out["actions"], out["links_refused"], note)
	}
	r.Station.SetVersion("4.15.6.20")
	r.Connect(nil)
	shxServeSpy(sv, "util", boxstation.SpyPage{Body: shxSpyFixture(t, "util.html")})
	out = r.Srv.OK("n4_spy_page", Args{"path": "util"})
	note, _ = out["note"].(string)
	if !reflect.DeepEqual(out["actions"], []any{"util/gc", "util/forceThreadDump"}) || !strings.HasPrefix(note, "4.15") ||
		!strings.Contains(note, "actions") {
		t.Errorf("4.15 page: actions %v, note %q", out["actions"], note)
	}
}

func TestSpyPageSaysWhenTheStationVersionIsNotKnownAndAddsNoRequest(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	r.Station.SetVersion("")
	r.Connect(nil)
	before := getCount(sv)
	out := r.Srv.OK("n4_spy_page", Args{"path": "metrics"})
	if out["note"] != "version not known" || getCount(sv) != before+1 {
		t.Errorf("note %v, GETs %d (were %d)", out["note"], getCount(sv), before)
	}
}
