package livewrite

import (
	"reflect"
	"strings"
	"testing"
)

const goodSpec = `{"scratch":{"parent":"/Drivers","name":"Fx"},
 "points":[{"name":"a","type":"control:NumericWritable","set":[{"slot":"s","value":1,"value_type":"baja:Double"}]}],
 "links":[{"from":"a","to":"/Facade/X","to_slot":"in"}],
 "checks":[{"name":"c","method":"GET","path":"/p","expect_status":200}]}`

// edit replaces old by new in goodSpec.
func edit(t *testing.T, old, new string) any {
	t.Helper()
	if !strings.Contains(goodSpec, old) {
		t.Fatalf("goodSpec has no %q", old)
	}
	v, err := decode([]byte(strings.Replace(goodSpec, old, new, 1)))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Rule: a good spec has no error, and every problem of a bad one is listed, in the order the shell script's jq program
// found them (the points, then links, checks, races, watch and ignore_keys); the messages are the script's own.
func TestSpecErrorsListEveryProblemInOrder(t *testing.T) {
	good, _ := decode([]byte(goodSpec))
	if got := specErrors(good); len(got) != 0 {
		t.Fatalf("good spec refused: %v", got)
	}
	for _, c := range []struct {
		name string
		spec any
		want []string
	}{
		{"scratch", edit(t, `"parent":"/Drivers"`, `"parent":"station:|slot:/Drivers"`),
			[]string{"scratch must be {parent: a slot path, name: a slot name}"}},
		{"api_base", edit(t, `"scratch"`, `"api_base":"x","scratch"`), []string{`api_base must be "" or start with /`}},
		{"no points", edit(t, `"points":[{"name":"a","type":"control:NumericWritable","set":[{"slot":"s","value":1,"value_type":"baja:Double"}]}]`, `"points":[]`),
			[]string{"points must be a non-empty array", "link from a: not a point of this spec"}},
		{"bad type", edit(t, `"control:NumericWritable"`, `"NumericWritable"`), []string{"point a: needs a name and a type module:Type"}},
		{"bad set", edit(t, `"value":1`, `"value":null`), []string{"point a: each set needs slot, value and value_type module:Type"}},
		{"unlinked", edit(t, `"from":"a"`, `"from":"b"`),
			[]string{"point a: no link starts at it, so no check can reach it (an unlinked slot reads unlinked)", "link from b: not a point of this spec"}},
		{"partner", edit(t, `"type":"control:NumericWritable"`, `"type":"control:NumericWritable","requires_partners":["z"]`),
			[]string{"point a: needs partner z, which the fixture does not make and link; the module would refuse the write limits-unknown"}},
		{"no links", edit(t, `"links":[{"from":"a","to":"/Facade/X","to_slot":"in"}]`, `"links":[]`),
			[]string{"point a: no link starts at it, so no check can reach it (an unlinked slot reads unlinked)", "links must hold 1 to 50 entries"}},
		{"bad link", edit(t, `"to_slot":"in"`, `"to_slot":"1"`), []string{"link needs from (a point name), to (a slot path) and to_slot (a slot name)"}},
		{"no checks", edit(t, `"checks":[{"name":"c","method":"GET","path":"/p","expect_status":200}]`, `"checks":[]`), []string{"the spec has no checks and no races"}},
		{"check", edit(t, `"method":"GET","path":"/p","expect_status":200`, `"method":"TRACE","path":"p","expect_status":99,"headers":{"a":1},"body":5,"auth":1`),
			[]string{"check c: method must be GET, POST, PUT, DELETE or PATCH", "check c: path must start with /",
				"check c: headers must be an object of strings", "check c: body must be an object, an array or a string",
				"check c: expect_status must be a status or a non-empty list of statuses",
				"check c: expect_jq and expect_contains are strings, auth a boolean"}},
		{"names", edit(t, `"checks":[{"name":"c"`, `"races":[{"name":"c","requests":[{"method":"GET","path":"/a"},{"method":"GET","path":"/a"}],"expect_statuses":[200,423]}],"checks":[{"name":"c"`),
			[]string{"name c is used twice among checks and races"}},
		{"race", edit(t, `"checks"`, `"races":[{"name":"r","requests":[{"method":"GET","path":"/a"}],"expect_statuses":[200,200]}],"checks"`),
			[]string{"race r: needs 2 or more requests", "race r: expect_statuses needs one status per request"}},
		{"watch and ignore", edit(t, `"checks"`, `"watch":["x"],"ignore_keys":[1],"checks"`), []string{"watch entries are slot paths", "ignore_keys are strings"}},
	} {
		if got := specErrors(c.spec); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// Rule: a point listed twice is named once, and the groups come in name order.
func TestDuplicatePointsAreNamedOnceInOrder(t *testing.T) {
	spec := edit(t, `"points":[{`, `"points":[{"name":"b","type":"x:Y"},{"name":"b","type":"x:Y"},{"name":"a","type":"x:Y"},{"name":"a","type":"x:Y"},{`)
	var dup []string
	for _, e := range specErrors(spec) {
		if strings.HasSuffix(e, "listed twice") {
			dup = append(dup, e)
		}
	}
	if want := []string{"point a: listed twice", "point b: listed twice"}; !reflect.DeepEqual(dup, want) {
		t.Errorf("got %q, want %q", dup, want)
	}
}
