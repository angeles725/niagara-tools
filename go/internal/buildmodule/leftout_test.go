package buildmodule

import (
	"strings"
	"testing"
)

// TestPartNotBuiltWarns (#1745): a build without --profiles names, in one WARN line each, the parts with a
// <MOD>-<profile>.gradle.kts it leaves out and how to build them; never one it builds or a test part.
func TestPartNotBuiltWarns(t *testing.T) {
	const wb = "build.sh: WARN — part Foo-wb not built (no .java, .js or .html under src/); pass --profiles rt,ux,wb to build it\n"
	part := func(p string) func(f *fixture) {
		return func(f *fixture) { f.write(f.root+"/Foo/Foo-"+p+"/Foo-"+p+".gradle.kts", "") }
	}
	for _, tc := range []struct {
		name  string
		setup func(f *fixture)
		flags []string
		warns []string
	}{
		{"a part with no sources", nil, nil, []string{wb}},
		{"a part auto-detection does not try", part("se"), nil,
			[]string{"build.sh: WARN — part Foo-se not built (auto-detection tries rt, ux, wb and doc only); pass --profiles rt,ux,se to build it\n", wb}},
		{"a test part", part("rtTest"), nil, []string{wb}},
		{"--profiles was given", nil, []string{"--profiles", "rt"}, nil},
		{"every part is built", func(f *fixture) { f.write(f.root+"/Foo/Foo-wb/src/rc/v.html", "") }, nil, nil},
	} {
		f := newFixture(t)
		f.signs()
		part("wb")(f)
		if tc.setup != nil {
			tc.setup(f)
		}
		if code := f.build(tc.flags...); code != ExitOK {
			t.Errorf("%s: exit %d\n%s%s", tc.name, code, f.out, f.err)
		}
		var got []string
		for _, ln := range strings.SplitAfter(f.out+f.err, "\n") {
			if strings.Contains(ln, "not built") {
				got = append(got, ln)
			}
		}
		if strings.Join(got, "") != strings.Join(tc.warns, "") {
			t.Errorf("%s: WARN lines\n%q\nwant\n%q", tc.name, got, tc.warns)
		}
	}
}
