package preflight

import (
	"strings"
	"testing"
)

// TestVersionDriftComparesOnlyRelatedTrees (#1749): a newer version elsewhere is drift only when it can be the
// same module's (a shared <name>-<profile>.gradle.kts name, anywhere the walk reaches) or the tree shares the
// directory or the repository of the gradle root, and the WARN says which.
func TestVersionDriftComparesOnlyRelatedTrees(t *testing.T) {
	v := func(path, version string) string { return path + "=defaultModuleVersion(\"" + version + "\")" }
	const me = "c/new/me/build.gradle.kts"
	for _, tc := range []struct {
		name  string
		files []string
		want  []string // "<sibling> <version> (<relation>)"; @ is the case directory
	}{
		{"unrelated client directories", []string{v(me, "1.0.0"), "c/new/me/Foo/Foo-rt/Foo-rt.gradle.kts=",
			v("c/clientA/build.gradle.kts", "2.3.2"), "c/clientA/Bar/Bar-rt/Bar-rt.gradle.kts=", v("loose/x.gradle.kts", "9.0.0")}, nil},
		{"the same module in another directory", []string{v(me, "1.0.0"), "c/new/me/Foo/Foo-rt/Foo-rt.gradle.kts=",
			v("c/clientA/build.gradle.kts", "2.3.2"), "c/clientA/Foo/Foo-ux/Foo-ux.gradle.kts="},
			[]string{"@/c/clientA 2.3.2 (same module Foo)"}},
		{"the same directory", []string{v(me, "1.0.0"), v("c/new/other/build.gradle.kts", "1.1.0")},
			[]string{"@/c/new/other 1.1.0 (same directory)"}},
		{"the same repository", []string{v(me, "1.0.0"), "c/.git/HEAD=", v("c/clientA/build.gradle.kts", "2.0.0")},
			[]string{"@/c/clientA 2.0.0 (same repository @/c)"}},
		{"a repository of its own inside it", []string{v(me, "1.0.0"), "c/.git/HEAD=",
			"c/clientA/.git/HEAD=", v("c/clientA/build.gradle.kts", "2.0.0")}, nil},
		{"a home directory under version control", []string{v(me, "1.0.0"), ".git/HEAD=", v("c/clientA/build.gradle.kts", "2.0.0")}, nil},
	} {
		d := t.TempDir()
		t.Setenv("HOME", d)
		mk(t, d, append(tc.files, "nh/")...)
		_, out, _ := pf((&fakeHost{}).host(), nil, "--jvm-dir", d, d+"/nh", d+"/c/new/me")
		var got, want []string
		for _, ln := range strings.Split(out, "\n") {
			if strings.Contains(ln, "version-drift") {
				got = append(got, ln)
			}
		}
		for _, w := range tc.want {
			f := strings.SplitN(strings.ReplaceAll(w, "@", d), " ", 3)
			want = append(want, "WARN  version-drift  "+d+"/c/new/me version 1.0.0 < sibling "+f[0]+" version "+f[1]+" "+f[2])
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: rows\n%q\nwant\n%q", tc.name, got, want)
		}
	}
}
