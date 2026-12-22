package timers

import "regexp"

// gates lists [method, apply, gate]: started()/atSteadyState() call begin*() gates and apply*() methods,
// and a release point (exit*/end*/finish*/leave*/on*Exit|Expired|Expiry|End*) calls one of those apply*()
// methods with no gate in its reach.
func (lc *lifecycle) gates() [][3]string {
	boot := ""
	for _, b := range []string{"started", "atSteadyState"} {
		if _, ok := lc.body[b]; ok {
			boot += lc.reachOf(b)
		}
	}
	var gs, as []string
	seen := map[string]bool{}
	lc.r.rx.calls(boot, func(id string) {
		if _, ok := lc.body[id]; !ok || seen[id] {
			return
		}
		switch {
		case beginName.MatchString(id):
			seen[id] = true
			gs = append(gs, id)
		case applyName.MatchString(id):
			seen[id] = true
			as = append(as, id)
		}
	})
	if len(gs) == 0 || len(as) == 0 {
		return nil
	}
	var out [][3]string
	for _, m := range lc.order {
		if !releaseName.MatchString(m) && !onEndName.MatchString(m) {
			continue
		}
		hit := ""
		for _, a := range as {
			if lc.r.rx.has(lc.body[m], notRef+a+sp+`*\(`) {
				hit = a
				break
			}
		}
		if hit == "" {
			continue
		}
		gated := false
		for _, g := range gs {
			gated = gated || lc.r.rx.has(lc.reachOf(m), notRef+g+sp+`*\(`)
		}
		if !gated {
			out = append(out, [3]string{m, hit, gs[0]})
		}
	}
	return out
}

var (
	beginName   = regexp.MustCompile(`^begin[A-Z]`)
	applyName   = regexp.MustCompile(`^apply[A-Z]`)
	releaseName = regexp.MustCompile(`^(exit|end|finish|leave)[A-Z]`)
	onEndName   = regexp.MustCompile(`^on[A-Za-z0-9_]*(Exit|Expired|Expiry|End)[A-Za-z0-9_]*$`)
)
