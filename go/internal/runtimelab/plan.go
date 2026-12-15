package runtimelab

import (
	"fmt"
	"strings"
)

// printPlan is the dry run: what a real run would do, and what it cannot. It contacts and writes nothing.
func (r *run) printPlan() {
	o := r.o
	r.say("plan (dry run: nothing was contacted or written)")
	if o.station != "" {
		r.say("station: %s (not contacted)", o.station)
	}
	r.say("lab components: %s/{%s} (type RuntimeLab:Lab*, see build-n4-module-kit/labs/README.md)", o.parent,
		strings.Join(labNames, ","))
	r.say("write scope: %s", o.parent)
	r.say("report directory: %s", o.out)
	for _, e := range catalog(&o) {
		if !o.wants(e.n) {
			continue
		}
		if e.manual != "" {
			r.say("%s  %s: operator checklist (the runner cannot run it: %s)", e.gap(), e.title, e.manual)
			continue
		}
		r.say("%s  %s:", e.gap(), e.title)
		for _, p := range e.plan {
			r.say("    %s", p)
		}
	}
	r.say("shape: guards -> start state -> create the 4 components -> experiments -> rollback newest first -> end state")
	r.say("to run for real: --run --station NAME --url URL --i-understand-this-writes " +
		"(a station name with lab, test or prueba in it, or --allow-station)")
}

func (r *run) say(format string, a ...any)  { fmt.Fprintf(r.s.Out, format+"\n", a...) }
func (r *run) warn(format string, a ...any) { fmt.Fprintf(r.s.Err, prog+": "+format+"\n", a...) }
