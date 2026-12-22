package n4kit

import (
	"os"
	"testing"
)

// A part the plan cannot read is refused as such, never reported as missing or as a scaffold (issue 1822, case 15).
func TestPlanJSONRefusesAPartItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads everything")
	}
	for _, rel := range []string{"/Foo", "/Foo/Foo-ux", "/Foo/Foo-ux/src", "/Foo/Foo-ux/src/rc"} {
		for _, profiles := range [][]string{nil, {"rt", "ux"}} {
			root := moduleRoot(t)
			must(t, os.Chmod(root+rel, 0o000))
			t.Cleanup(func() { os.Chmod(root+rel, 0o755) })
			code, r, errs := planCall(t, []string{root}, append([]string{"--plan-json", "build", root, "Foo"}, profiles...)...)
			if code != 2 || r.Status != "rejected" || r.Profiles != nil || len(r.Effects.Planned) != 0 || len(r.Findings) != 1 ||
				r.Findings[0].ID != "input.unreadable" || errs != "n4kit: --plan-json: a part of the module cannot be read\n" {
				t.Errorf("%s %v: code %d stderr %q result %+v", rel, profiles, code, errs, r)
			}
			must(t, os.Chmod(root+rel, 0o755))
		}
	}
}
