package lintindex

import (
	"reflect"
	"testing"
)

// The devguide cite forms of the guides count as a citation of the official help, as [CERT-doc and niagara-help/
// do: `devguide <file>.txt`, `devguide <version> <file>.txt:<lines>` and `devguide-clean/<path>.txt`. A mention of the
// devguide with no page (`devguide source`, `devguide says`) and a retro id (`devguide415-r2-...`) do not.
func TestGuideRefsCountsTheDevguideCiteForms(t *testing.T) {
	t.Parallel()
	cites := []string{
		"[ev: devguide `execution.txt`; code x]",
		"per devguide 4.15.6.20 `control.txt:28`)",
		"(devguide security/csrfProtection.txt:102-110`;",
		"devguide-clean/execution.txt:44,46",
		"[ev: devguide `slot-o-matic.txt`]",
	}
	for _, c := range cites {
		g := []Guide{{"types/a.md", "lint-x.sh\n" + c + "\n"}}
		if _, d := GuideRefs(g, "lint-x.sh"); !reflect.DeepEqual(d, []string{"types/a.md:2"}) {
			t.Errorf("%q: doc = %v, want types/a.md:2", c, d)
		}
	}
	for _, c := range []string{
		"the devguide says so",
		"(devguide source `alarm-rt/javax/baja/alarm/BAlarmClass.java`)",
		"[ev: retro devguide415-r2-drivers-protocols \u03949]",
		"devguide 4.15.6.20 without a page",
	} {
		g := []Guide{{"types/a.md", "lint-x.sh\n" + c + "\n"}}
		if _, d := GuideRefs(g, "lint-x.sh"); d != nil {
			t.Errorf("%q: doc = %v, want none", c, d)
		}
	}
}
