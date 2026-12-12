package distmanifest

import (
	"strings"
	"testing"
)

const factsFull = `{"host":{"osName":"syn-os","osVersion":"10.0","architecture":"syn-arch","nreVersion":"4.14.0.162","vmVersion":"11.0.1"},
 "modules":[{"name":"alpha","version":"4.14.0.162"},{"name":"beta","version":"4.15.0.1"}]}`

func manifest(t *testing.T) Manifest {
	t.Helper()
	m, err := Parse([]byte(synthManifest))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLoadFactsArrayAndMapForms(t *testing.T) {
	f, err := LoadFacts(writeFile(t, "f.json", factsFull))
	if err != nil || f.Modules["beta"] != "4.15.0.1" || f.Host.OSName != "syn-os" {
		t.Fatalf("array form: %+v %v", f, err)
	}
	f, err = LoadFacts(writeFile(t, "f.json", `{"modules":{"alpha":"1"}}`))
	if err != nil || f.Modules["alpha"] != "1" {
		t.Fatalf("map form: %+v %v", f, err)
	}
}

func TestLoadFactsRefusals(t *testing.T) {
	for _, body := range []string{"nope", `{"modules":5}`, `{"modules":[{"name":""}]}`} {
		if _, err := LoadFacts(writeFile(t, "f.json", body)); err == nil {
			t.Errorf("LoadFacts(%q) = nil error", body)
		}
	}
	if _, err := LoadFacts(t.TempDir() + "/absent.json"); err == nil {
		t.Error("a missing facts file loaded")
	}
	if _, err := LoadFacts(writeFile(t, "f.json", strings.Repeat(" ", MaxFactsBytes+1))); err == nil {
		t.Error("an oversized facts file loaded")
	}
}

func TestCompareNothingUnmet(t *testing.T) {
	f, _ := LoadFacts(writeFile(t, "f.json", factsFull))
	unmet, skipped := Compare(manifest(t), f)
	if len(unmet) != 0 {
		t.Errorf("unmet = %+v", unmet)
	}
	if len(skipped) != 2 { // brand and part: the facts shape has no field for them
		t.Errorf("skipped = %+v", skipped)
	}
}

func TestCompareNamesEachUnmet(t *testing.T) {
	f, _ := LoadFacts(writeFile(t, "f.json", `{"host":{"osName":"other-os","osVersion":"10.0","architecture":"x","nreVersion":"4.13.0.1","vmVersion":"11.0.1"},"modules":[{"name":"beta","version":"4.13.0.1"}]}`))
	unmet, _ := Compare(manifest(t), f)
	got := map[string]string{}
	for _, u := range unmet {
		got[u.Dep.Kind+":"+u.Dep.Name] = u.Target
	}
	want := map[string]string{
		"os:syn-os": "name other-os", "arch:syn-arch": "name x", "nre:syn-nre": "4.13.0.1",
		"module:alpha": "not on the target", "module:beta": "4.13.0.1",
	}
	if len(got) != len(want) {
		t.Errorf("unmet = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: target = %q, want %q", k, got[k], v)
		}
	}
}

func TestMeetsRelations(t *testing.T) {
	cases := []struct {
		rel, want, have string
		ok              bool
	}{
		{"exact", "1.2", "1.2", true}, {"exact", "1.2", "1.2.0", false}, {"minimum", "1.2", "1.10", true},
		{"minimum", "1.10", "1.2", false}, {"", "1.2", "1.2.0", true}, {"maximum", "1.2", "1.1", true},
		{"maximum", "1.2", "1.3", false}, {"exact", "", "anything", true}, {"odd", "1", "1", true}, {"odd", "1", "2", false},
	}
	for _, c := range cases {
		if got := meets(c.rel, c.want, c.have); got != c.ok {
			t.Errorf("meets(%q, %q, %q) = %v, want %v", c.rel, c.want, c.have, got, c.ok)
		}
	}
}
