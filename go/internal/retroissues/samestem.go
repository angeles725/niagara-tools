package retroissues

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/retrogh"
	"github.com/angeles725/niagara-tools/go/internal/retrorows"
)

// sharedKitStems are the stems that two kit retros of the run hold in different kits (build-n4-module-kit/retros and
// mcp-n4-kit/retros). Such a retro is named "<kit>/<stem>" in its marker, signature and titles, so the two never share
// a marker; a stem that is unique in the run keeps its bare name, so no marker filed before changes. The qualified name
// follows the run: a retro whose twin is not on the command line is bare again. Two paths of one kit with one stem are
// not listed here: they still fail as "share the name" in collect. Outside the kit the alias is the only name.
func sharedKitStems(o options) map[string]bool {
	kits := map[string]map[string]bool{} // stem -> the kits that hold it
	for _, path := range o.files {
		if kd, ok := kitDirOf(o.kitRoot, path); ok {
			stem := retrorows.Stem(path)
			if kits[stem] == nil {
				kits[stem] = map[string]bool{}
			}
			kits[stem][kd.kit] = true
		}
	}
	shared := map[string]bool{}
	for stem, k := range kits {
		shared[stem] = len(k) > 1
	}
	return shared
}

// existing is the issue that already carries the marker of d.
//
// A kit-qualified retro (see sharedKitStems) first looks for its own marker. Runs before the stem was shared could only
// have filed one of the two retros, under the bare stem, and that marker does not say which kit it was. The issue it
// marks holds the text of the row it was filed from (body or a comment), so a bare marker counts for the qualified
// retro only when its issue holds this retro's row text: the issue is then this row's, never a second one. A bare marker
// whose issue holds other text belongs to the twin (or to a row edited since) and is ignored; such a row is planned as
// new, still checked by the dedup search against every labeled issue, and a probable duplicate is commented on, not
// filed. Only a row edited after it was filed under the bare stem, and then worded too differently for the search to
// match it, can be filed a second time.
func (a *app) existing(d delta) (retrogh.Issue, bool) {
	if is, ok := a.markers[d.key()]; ok || d.bare == "" {
		return is, ok
	}
	is, ok := a.markers[d.bare+" "+d.row.ID]
	if !ok {
		return retrogh.Issue{}, false
	}
	for _, text := range append([]string{is.Body}, is.Comments...) {
		if strings.Contains(text, d.row.Text) {
			return is, true
		}
	}
	return retrogh.Issue{}, false
}
