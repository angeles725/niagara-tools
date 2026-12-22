package blackbox

// n4_spy_page: one diagnostics page of the station's spy tree as data. The pages are recorded
// answers of a laboratory station (Niagara 4.15), anonymized.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestSpyPageReturnsTheTablesOfAPageAsData(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	out := r.Srv.OK("n4_spy_page", Args{"path": "metrics"})
	if out["status"] != "ok" || out["http_status"] != 200.0 || out["path"] != "metrics" || out["title"] != "metrics" ||
		out["truncated"] != false {
		t.Errorf("out = %v", out)
	}
	tables := objects(out["tables"])
	if len(tables) != 2 || out["row_count"] != 9.0 {
		t.Fatalf("tables = %v", out["tables"])
	}
	want := map[string]any{"title": "Global Capacity", "header": []any{"Type", "Limit", "Used"}, "rows": []any{
		[]any{"Networks", "none", "10"}, []any{"Devices", "none", "11"}, []any{"Points", "none", "36"},
		[]any{"Links", "none", "94"}, []any{"Histories", "none", "14"}, []any{"Schedules", "none", "5"}}}
	if !reflect.DeepEqual(tables[1], want) {
		t.Errorf("capacity table = %v", tables[1])
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/metrics"})
}

func TestSpyPageListsChildPagesAsRelativePathsThatCanBeReadNext(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	out := r.Srv.OK("n4_spy_page", nil)
	links := objects(out["links"])
	if out["title"] != "Index" || len(links) != 19 || !reflect.DeepEqual(links[5], map[string]any{"name": "util", "path": "util", "kind": "page"}) {
		t.Fatalf("title %v, links %v", out["title"], out["links"])
	}
	child := r.Srv.OK("n4_spy_page", Args{"path": links[5]["path"]})
	if got := objects(child["links"]); len(got) != 1 || got[0]["path"] != "util/JMX Info" {
		t.Errorf("util links = %v", child["links"])
	}
	r.Srv.OK("n4_spy_page", Args{"path": "util/JMX Info"})
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/", "/ord?spy:/util", "/ord?spy:/util/JMX%20Info"})
}

func TestSpyPageRefusesUnsafePathsBeforeAnyRequest(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	before := getCount(sv)
	for _, bad := range []string{"spy:/metrics", "https://other.invalid/x", "//other.invalid/x", "../metrics",
		"util/../../file/config.bog", "metrics|bql:select name from baja:Component", "logSetup?level=FINE",
		"a&b=c", "util/%2e%2e", "a;b", `a\b`, "a\nb", "a\u0085b", "a\u009bb", "util/gc", "util/forceThreadDump", "/Util/GC",
		"util/gc$3ftoken$3dbogus", "UTIL/GC$3FTOKEN$3D1", "nav/localhost/station/x$3ftoken$3dbogus",
		"sysManagers/engineManager/resetHogs", "logSetup/FINE-box", "webFileCache/c/clearCache",
		"niagaraNetwork/reachableStations/x", "webDevSetup/enable-x"} {
		if text := r.Srv.Err("n4_spy_page", Args{"path": bad}); !strings.Contains(text, "refusing spy path") {
			t.Errorf("%q: %q", bad, text)
		}
	}
	if got := shxSpyRequests(sv); len(got) != 0 || getCount(sv) != before {
		t.Errorf("a refused path reached the station: %q (%d GETs, were %d)", got, getCount(sv), before)
	}
}

func TestSpyPageNamesTheActionsOfAPageAndNeverTheirFormFields(t *testing.T) {
	t.Parallel()
	r, _ := shxSpyRig(t)
	res := r.Srv.Call("n4_spy_page", Args{"path": "util"})
	if got := res.Structured["actions"]; !reflect.DeepEqual(got, []any{"util/gc", "util/forceThreadDump"}) {
		t.Errorf("actions = %v", got)
	}
	if strings.Contains(res.Text, "FIXTURE-CSRF") || strings.Contains(res.Text, "csrf") {
		t.Errorf("a form field leaked: %s", res.Text)
	}
}

func TestSpyPageAnswersATypedStatusForAPageItCannotRead(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	shxServeSpy(sv, "securityInfo", boxstation.SpyPage{Status: 403})
	shxServeSpy(sv, "gone", boxstation.SpyPage{Status: 404})
	shxServeSpy(sv, "csv", boxstation.SpyPage{Body: []byte("a,b\n1,2\n"), ContentType: "text/csv"})
	for path, want := range map[string][2]any{"securityInfo": {"forbidden", 403.0}, "gone": {"not_found", 404.0},
		"nope": {"not_found", 200.0}, "csv": {"not_html", 200.0}} {
		out := r.Srv.OK("n4_spy_page", Args{"path": path})
		if out["status"] != want[0] || out["http_status"] != want[1] {
			t.Errorf("%s: status %v, http_status %v", path, out["status"], out["http_status"])
		}
		if _, has := out["tables"]; has {
			t.Errorf("%s: an unreadable page carries tables: %v", path, out)
		}
	}
	if hint, _ := r.Srv.OK("n4_spy_page", Args{"path": "securityInfo"})["hint"].(string); !strings.Contains(hint, "spy") {
		t.Errorf("hint = %q", hint)
	}
}

func TestSpyPageCapsRowsAndBytesAndSaysWhichCapCut(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	out := r.Srv.OK("n4_spy_page", Args{"path": "metrics", "max_rows": 4})
	if out["truncated"] != true || out["row_count"] != 4.0 || !reflect.DeepEqual(out["truncated_by"], []any{"max_rows"}) {
		t.Errorf("row cap: %v", out)
	}
	big := "<table><tr><td>" + strings.Repeat("x", 1500) + "</td></tr><tr><td>tail</td></tr></table>"
	shxServeSpy(sv, "big", boxstation.SpyPage{Body: []byte(big)})
	out = r.Srv.OK("n4_spy_page", Args{"path": "big", "max_bytes": 1024})
	if out["truncated"] != true || out["size_bytes"] != 1024.0 || !reflect.DeepEqual(out["truncated_by"], []any{"max_bytes"}) {
		t.Errorf("byte cap: %v", out)
	}
}

func TestSpyPageWithARefusedLoginIsAnAuthErrorNotAStatus(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	sv.SetPassword("changed")
	if text := r.Srv.Err("n4_spy_page", Args{"path": "metrics"}); !strings.Contains(text, "401") {
		t.Errorf("error = %q", text)
	}
}

func TestSpyPageNeedsASessionAndNoWriteMode(t *testing.T) {
	t.Parallel()
	r := NewRig(t, nil)
	tool := toolsByName(t, r.Srv)["n4_spy_page"]
	if Dig(tool, "annotations", "readOnlyHint") != true {
		t.Errorf("tools/list entry = %v", tool)
	}
	if text := r.Srv.Err("n4_spy_page", Args{"path": "metrics"}); !strings.Contains(text, "n4_connect") {
		t.Errorf("without a session: %q", text)
	}
}

func TestSpyPageNeverReturnsFormFieldContentEvenInsideATableCell(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	shxServeSpy(sv, "form", boxstation.SpyPage{Body: []byte("<table><tr><td><form method=post action='/ord?spy:/util/x?csrfToken=FIELDX'>" +
		"<textarea name=t>FIELDX</textarea><select><option>FIELDX</select><button>FIELDX</button></form>label</td></tr></table>")})
	res := r.Srv.Call("n4_spy_page", Args{"path": "form"})
	if strings.Contains(res.Text, "FIELDX") {
		t.Errorf("a form field or a form action's query was returned: %s", res.Text)
	}
	if !reflect.DeepEqual(res.Structured["actions"], []any{"util/x"}) ||
		!reflect.DeepEqual(Dig(objects(res.Structured["tables"])[0], "rows"), []any{[]any{"label"}}) {
		t.Errorf("out = %v", res.Structured)
	}
}

// The reply is bounded as a whole: a page built to amplify (empty tables, one row of many
// cells, one long link name) comes back small and marked truncated.
func TestSpyPageBoundsTheWholeReplyWhateverThePageHolds(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	for name, c := range map[string]struct{ body, cut string }{
		"tables": {strings.Repeat("<table></table>", 139000), "tables"},
		"cells":  {"<table><tr>" + strings.Repeat("<td>", 400000) + "</tr></table>", "row_cells"},
		"name":   {"<a href='/ord?spy:/x'>" + strings.Repeat("n", 1500000) + "</a>", "name"},
	} {
		shxServeSpy(sv, name, boxstation.SpyPage{Body: []byte(c.body)})
		res := r.Srv.Call("n4_spy_page", Args{"path": name, "max_rows": 1, "max_bytes": 16777216})
		if len(res.Text) > 64<<10 || res.Structured["truncated"] != true ||
			!reflect.DeepEqual(res.Structured["truncated_by"], []any{c.cut}) {
			t.Errorf("%s: a reply of %d bytes, truncated %v by %v", name, len(res.Text), res.Structured["truncated"],
				res.Structured["truncated_by"])
		}
	}
}

// spy414Util is the util page of a 4.14 station: no form, every action is a link whose name
// holds the session's token.
func spy414Util(t *testing.T) []byte { return shxSpyFixture(t, "util-4.14.html") }

func TestSpyPageDoesNotReturnTheTokenedLinksOfA414PageAndNamesThemRefused(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	shxServeSpy(sv, "util", boxstation.SpyPage{Body: spy414Util(t)})
	res := r.Srv.Call("n4_spy_page", Args{"path": "util"})
	if res.Structured["status"] != "ok" || !reflect.DeepEqual(res.Structured["links"],
		[]any{map[string]any{"name": "JMX Info", "path": "util/JMX Info", "kind": "page"}}) {
		t.Fatalf("out = %v", res.Structured)
	}
	wantRefused := []any{map[string]any{"path": "util/gc", "rule": "tokened_link"},
		map[string]any{"path": "util/forceThreadDump", "rule": "tokened_link"}}
	if !reflect.DeepEqual(res.Structured["links_refused"], wantRefused) || res.Structured["links_skipped"] != 2.0 ||
		!reflect.DeepEqual(res.Structured["actions"], []any{}) {
		t.Errorf("links_refused %v, links_skipped %v, actions %v", res.Structured["links_refused"], res.Structured["links_skipped"],
			res.Structured["actions"])
	}
	if strings.Contains(res.Text, "FIXTURE-TOKEN") || strings.Contains(strings.ToLower(res.Text), "$3d") {
		t.Errorf("the token is in the reply: %s", res.Text)
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/util"})
}

func TestSpyPageRefusalNamesTheRuleAndNeverEchoesTheToken(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	before := getCount(sv)
	text := r.Srv.Err("n4_spy_page", Args{"path": "util/gc$3ftoken$3dFIXTURE-TOKEN-VALUE"})
	for _, want := range []string{"tokened_link", "$3ftoken$3d", "not an action", `"util/gc"`} {
		if !strings.Contains(text, want) {
			t.Errorf("refusal %q lacks %q", text, want)
		}
	}
	if strings.Contains(text, "FIXTURE-TOKEN") {
		t.Errorf("the refusal echoes the token: %q", text)
	}
	if text = r.Srv.Err("n4_spy_page", Args{"path": "sysManagers/engineManager/resetHogs"}); !strings.Contains(text, "action_page") ||
		!strings.Contains(text, "engineManager") {
		t.Errorf("refusal = %q", text)
	}
	if got := shxSpyRequests(sv); len(got) != 0 || getCount(sv) != before {
		t.Errorf("a refused path reached the station: %q", got)
	}
}

func TestSpyPageStillReadsPagesThatOnlyLookLikeActions(t *testing.T) {
	t.Parallel()
	r, sv := shxSpyRig(t)
	for _, path := range []string{"nav/localhost/station/Reset", "sysManagers/engineManager/hogs", "sysManagers/engineManager"} {
		shxServeSpy(sv, path, boxstation.SpyPage{Body: shxSpyFixture(t, "metrics.html")})
		if out := r.Srv.OK("n4_spy_page", Args{"path": path, "allow_costly": true}); out["status"] != "ok" || out["path"] != path {
			t.Errorf("%s: out = %v", path, out)
		}
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/nav/localhost/station/Reset",
		"/ord?spy:/sysManagers/engineManager/hogs", "/ord?spy:/sysManagers/engineManager"})
}

func TestSpyPageOn415KeepsItsActionsAndHasNoRefusedLinks(t *testing.T) {
	t.Parallel()
	r, _ := shxSpyRig(t)
	res := r.Srv.Call("n4_spy_page", Args{"path": "util"})
	if !reflect.DeepEqual(res.Structured["actions"], []any{"util/gc", "util/forceThreadDump"}) {
		t.Errorf("actions = %v", res.Structured["actions"])
	}
	for _, key := range []string{"links_refused", "links_skipped"} {
		if _, has := res.Structured[key]; has {
			t.Errorf("%s = %v on a page with no refused link", key, res.Structured[key])
		}
	}
}
