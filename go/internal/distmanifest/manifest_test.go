package distmanifest

import (
	"strings"
	"testing"
)

func TestParseManifest(t *testing.T) {
	m, err := Parse([]byte(synthManifest))
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "backupdist" || m.Vendor != "Tridium" || m.HostID != "Syn-1" || m.LicenseMode != "Perpetual" {
		t.Errorf("header fields: %+v", m)
	}
	if !m.HasValidator || m.Accounts != 2 || !m.NoRunningApp || !m.Reboot {
		t.Errorf("flags: validator=%v accounts=%d noRunningApp=%v reboot=%v", m.HasValidator, m.Accounts, m.NoRunningApp, m.Reboot)
	}
	kinds := map[string]string{}
	for _, d := range m.Deps {
		kinds[d.Kind+":"+d.Name] = d.Version + "/" + d.Rel
	}
	want := map[string]string{
		"os:syn-os": "10.0/exact", "arch:syn-arch": "/minimum", "nre:syn-nre": "4.14.0.162/exact", "vm:syn-vm": "11.0.1/exact",
		"brand:syn-brand": "/minimum", "module:alpha": "4.14.0.162/exact", "module:beta": "4.14.0.162/minimum", "part:syn-part": "1/minimum",
	}
	if len(kinds) != len(want) {
		t.Errorf("deps = %v", kinds)
	}
	for k, v := range want {
		if kinds[k] != v {
			t.Errorf("dep %s = %q, want %q", k, kinds[k], v)
		}
	}
	if len(m.Rules) != 4 || m.Rules[0] != (Rule{Kind: "dir", Name: "~stations", Clean: true}) || m.Rules[1].Replace != "always" {
		t.Errorf("rules = %+v", m.Rules)
	}
	if got := strings.Join(m.CleanDirs(), ","); got != "~stations" {
		t.Errorf("CleanDirs = %q", got)
	}
}

func TestParseTargetOS(t *testing.T) {
	m, _ := Parse([]byte(synthManifest))
	os, ok := m.TargetOS()
	if !ok || os.Name != "syn-os" || os.Version != "10.0" {
		t.Errorf("TargetOS = %+v %v", os, ok)
	}
	m2, _ := Parse([]byte(`<dist name="x"/>`))
	if _, ok := m2.TargetOS(); ok {
		t.Error("TargetOS found an os in a manifest without one")
	}
}

func TestParseNoRunningAppFallsBackToNoStation(t *testing.T) {
	m, err := Parse([]byte(`<dist name="x" noStation="true"/>`))
	if err != nil || !m.NoRunningApp {
		t.Errorf("noStation fallback: %+v %v", m, err)
	}
}

func TestParseRefusals(t *testing.T) {
	for _, c := range []struct{ name, xml, want string }{
		{"not xml", "no xml here", "dist.xml"},
		{"wrong root", "<other/>", "root element"},
		{"unclosed", "<dist><a>", "dist.xml"},
		{"empty", "", "dist.xml"},
	} {
		if _, err := Parse([]byte(c.xml)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

func TestParseDepthCap(t *testing.T) {
	deep := "<dist>" + strings.Repeat("<a>", 200) + strings.Repeat("</a>", 200) + "</dist>"
	if _, err := Parse([]byte(deep)); err == nil || !strings.Contains(err.Error(), "deeper") {
		t.Errorf("deep manifest: err = %v", err)
	}
}

func TestParseKeepsNoSecret(t *testing.T) {
	m, _ := Parse([]byte(synthManifest))
	if s := strings.Join([]string{m.Name, m.Vendor, m.Version, m.HostID, m.LicenseMode}, " "); strings.Contains(s, "SYNTHETIC") {
		t.Errorf("secret text in header fields: %s", s)
	}
}
