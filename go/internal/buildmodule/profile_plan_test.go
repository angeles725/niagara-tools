package buildmodule

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// treeDigest is one hash of every path, mode and file content under dir: equal digests mean nothing was written.
func (f *fixture) treeDigest(dir string) string {
	f.t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		h.Write([]byte(path + "\x00" + info.Mode().String() + "\x00"))
		if d.Type().IsRegular() {
			h.Write([]byte(f.read(path)))
		}
		return nil
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// siblings adds parts that are not Foo's: another module, a part outside autoProfiles, parts at the wrong level
// and look-alike names. None of them may change an auto-detected plan.
func (f *fixture) siblings() {
	for _, dir := range []string{"/Bar/Bar-rt", "/Foo/Foo-se", "/Foo-doc", "/Foo/Foo-doc.bak", "/Foo/FooX-wb", "/Foo/Foo-wb/Foo-wb"} {
		f.write(f.root+dir+"/build.gradle", "")
		f.write(f.root+dir+"/src/com/x/B.java", "")
	}
}

// TestPlanProfiles: the typed outcome of offline profile planning, which writes nothing.
func TestPlanProfiles(t *testing.T) {
	rtux := []string{":Foo-rt:clean", ":Foo-rt:slotomatic", ":Foo-rt:jar", ":Foo-ux:clean", ":Foo-ux:slotomatic", ":Foo-ux:jar"}
	withDoc := func(f *fixture) {
		f.write(f.root+"/Foo/Foo-doc/Foo-doc.gradle.kts", "")
		f.write(f.root+"/Foo/Foo-doc/src/doc/index.html", "")
	}
	addSe := func(f *fixture) {
		f.write(f.root+"/Foo/Foo-se/build.gradle", "")
		f.write(f.root+"/Foo/Foo-se/src/B.java", "")
	}
	cases := []struct {
		name      string
		setup     func(f *fixture)
		requested []string
		explicit  bool
		target    string
		want      ProfilePlan // Request is filled in by the loop
	}{
		{"auto: sources select, a scaffold is skipped, a missing part is absent", nil, nil, false, "4.13", ProfilePlan{
			Status: ProfilesPlanned, Selected: []string{"rt", "ux"}, Absent: []string{"doc"}, Scaffold: []string{"wb"}, Effects: rtux}},
		{"auto: unrelated siblings change nothing", (*fixture).siblings, nil, false, "4.13", ProfilePlan{
			Status: ProfilesPlanned, Selected: []string{"rt", "ux"}, Absent: []string{"doc"}, Scaffold: []string{"wb"}, Effects: rtux}},
		{"auto: a doc part is last and has no slotomatic", withDoc, nil, false, "4.13", ProfilePlan{
			Status: ProfilesPlanned, Selected: []string{"rt", "ux", "doc"}, Scaffold: []string{"wb"},
			Effects: append(append([]string{}, rtux...), ":Foo-doc:clean", ":Foo-doc:jar")}},
		{"auto: no part has sources", func(f *fixture) {
			os.RemoveAll(f.root + "/Foo/Foo-rt/src/com")
			os.RemoveAll(f.root + "/Foo/Foo-ux/src/rc")
		}, nil, false, "4.13", ProfilePlan{Status: ProfilesNone, Absent: []string{"doc"}, Scaffold: []string{"rt", "ux", "wb"}}},
		{"auto: no target version is an unknown", nil, nil, false, "", ProfilePlan{
			Status: ProfilesPlanned, Selected: []string{"rt", "ux"}, Absent: []string{"doc"}, Scaffold: []string{"wb"},
			Unknowns: []string{"target"}, Effects: rtux}},
		{"required parts are built in their order, a scaffold forced", nil, []string{"wb", "rt"}, true, "4.13", ProfilePlan{
			Status: ProfilesPlanned, Selected: []string{"wb", "rt"}, Required: []string{"wb", "rt"},
			Effects: []string{":Foo-wb:clean", ":Foo-wb:slotomatic", ":Foo-wb:jar", ":Foo-rt:clean", ":Foo-rt:slotomatic", ":Foo-rt:jar"}}},
		{"a required part without a directory rejects the plan", nil, []string{"se", "rt", "xx"}, true, "4.13", ProfilePlan{
			Status: ProfilesMissing, Required: []string{"se", "rt", "xx"}, Absent: []string{"se", "xx"},
			Unknowns: []string{"profile se", "profile xx"}}},
		{"a required part outside autoProfiles is built and reported", addSe, []string{"se"}, true, "4.13", ProfilePlan{
			Status: ProfilesPlanned, Selected: []string{"se"}, Required: []string{"se"}, Unknowns: []string{"profile se"},
			Effects: []string{":Foo-se:clean", ":Foo-se:slotomatic", ":Foo-se:jar"}}},
		{"an explicit empty list plans nothing", nil, nil, true, "4.13", ProfilePlan{Status: ProfilesNone}},
	}
	for _, c := range cases {
		f := newFixture(t)
		if c.setup != nil {
			c.setup(f)
		}
		req := ProfileRequest{Root: f.root, Module: "Foo", Home: f.home, Target: c.target, Requested: c.requested, Explicit: c.explicit}
		before := f.treeDigest(f.dir)
		got := PlanProfiles(req)
		c.want.Request = req
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
		if f.treeDigest(f.dir) != before {
			t.Errorf("%s: planning wrote to the tree", c.name)
		}
	}
}
