package distmanifest

import (
	"strings"
	"testing"
)

func TestCheckName(t *testing.T) {
	good := []string{"stations/S/config.bog", "~stations/x", "META-INF/dist.xml", "a..b/c", "dir/", ".kr"}
	for _, n := range good {
		if err := CheckName(n); err != nil {
			t.Errorf("CheckName(%q) = %v, want nil", n, err)
		}
	}
	bad := []string{"../x", "a/../b", "a/..", "..", "/etc/x", `\x`, `a\..\b`, "C:/x", "c:x", "a\x00b", ""}
	for _, n := range bad {
		if err := CheckName(n); err == nil {
			t.Errorf("CheckName(%q) = nil, want a refusal", n)
		}
	}
}

func TestReadReturnsNamesAndManifest(t *testing.T) {
	p := writeDist(t, entry{"stations/S/config.bog", "x"}, entry{ManifestPath, synthManifest})
	a, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Names) != 2 || a.Names[0] != "stations/S/config.bog" {
		t.Errorf("Names = %v", a.Names)
	}
	if string(a.Manifest) != synthManifest {
		t.Errorf("manifest differs: %d bytes", len(a.Manifest))
	}
}

func TestReadRefusals(t *testing.T) {
	cases := []struct {
		name    string
		entries []entry
		want    string
	}{
		{"no manifest", []entry{{"a", "x"}}, "no META-INF/dist.xml"},
		{"dotdot", []entry{{"../evil", "x"}, {ManifestPath, synthManifest}}, "refused"},
		{"absolute", []entry{{"/etc/evil", "x"}, {ManifestPath, synthManifest}}, "refused"},
		{"two manifests", []entry{{ManifestPath, "<dist/>"}, {ManifestPath, "<dist/>"}}, "two META-INF/dist.xml"},
		{"too big", []entry{{ManifestPath, strings.Repeat("a", MaxManifestBytes+1)}}, "larger than"},
	}
	for _, c := range cases {
		_, err := Read(writeDist(t, c.entries...))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

func TestReadNotAZipOrMissing(t *testing.T) {
	if _, err := Read(writeFile(t, "x.dist", "not a zip")); err == nil {
		t.Error("a non-zip file read without error")
	}
	if _, err := Read(t.TempDir() + "/absent.dist"); err == nil {
		t.Error("a missing file read without error")
	}
	if _, err := Read(t.TempDir()); err == nil {
		t.Error("a directory read without error")
	}
}
