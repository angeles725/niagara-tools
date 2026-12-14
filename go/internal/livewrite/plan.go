package livewrite

import (
	"fmt"
	"strings"
)

// callsUp is the JSON-lines file of the fixture: connect, folder, points, slot values, ONE link batch.
func (p *plan) callsUp(station string) []string {
	spec := p.spec
	var out []string
	out = append(out, line(obj{{"tool", "n4_connect"}, {"args", obj{{"station", station}, {"expected_station", station}}}}))
	create := func(parent string, name, typ any) string {
		return line(obj{{"tool", "n4_create_component"}, {"write", true},
			{"args", obj{{"parent_ord", parent}, {"name", name}, {"type", typ}}}})
	}
	out = append(out, create(ord(p.scrParent), get(get(spec, "scratch"), "name"), "baja:Folder"))
	points := list(get(spec, "points"))
	for _, pt := range points {
		out = append(out, create(ord(p.scrPath), get(pt, "name"), get(pt, "type")))
	}
	for _, pt := range points {
		sets := list(orDefault(get(pt, "set"), []any{}))
		if len(sets) == 0 {
			continue
		}
		var writes []any
		for _, s := range sets {
			writes = append(writes, obj{{"ord", ord(p.scrPath + "/" + show(get(pt, "name")))}, {"slot", get(s, "slot")},
				{"value", tostring(get(s, "value"))}, {"value_type", get(s, "value_type")}})
		}
		out = append(out, line(obj{{"tool", "n4_set_slot"}, {"write", true}, {"args", obj{{"writes", writes}}}}))
	}
	var links []any
	for _, l := range list(get(spec, "links")) {
		links = append(links, obj{{"source_ord", ord(p.scrPath + "/" + show(get(l, "from")))},
			{"source_slot", orDefault(get(l, "from_slot"), "out")}, {"target_ord", ord(show(get(l, "to")))},
			{"target_slot", get(l, "to_slot")}})
	}
	return append(out, line(obj{{"tool", "n4_create_link"}, {"write", true}, {"args", obj{{"links", links}}}}))
}

// tostring is jq's tostring: a string as it is, anything else as JSON.
func tostring(v any) string { return show(v) }

// callsSnapshot is reads only: the state a run starts and ends in.
func (p *plan) callsSnapshot(station string) []string {
	out := []string{line(obj{{"tool", "n4_connect"}, {"args", obj{{"station", station}, {"expected_station", station}}}})}
	for _, w := range p.watch {
		out = append(out, line(obj{{"tool", "n4_list_links"}, {"args", obj{{"ord", ord(w)}, {"depth", 2}}}}))
	}
	return append(out, line(obj{{"tool", "n4_navigate"}, {"args", obj{{"ord", ord(p.scrParent)}, {"depth", 1}}}}))
}

// printPlan is the dry run: the fixture, the checks and the shape of a run. Nothing is contacted.
func (l *lwc) printPlan() {
	p := l.plan
	l.say("DRY RUN: nothing is sent to any station, no binary runs, no credential file is read")
	l.say("module: %s", p.module)
	if st := l.opt.station; st != "" {
		l.say("station: %s (not contacted)", strings.SplitN(st, "=", 2)[0])
	} else {
		l.say("station: none given (a real run needs --station NAME=URL)")
	}
	l.say("fixture (made by script, removed by script):")
	l.say("  folder  %s  (n4_create_component baja:Folder under %s)", p.scrPath, p.scrParent)
	for _, pt := range list(get(p.spec, "points")) {
		partners := ""
		if rp := list(orDefault(get(pt, "requires_partners"), []any{})); len(rp) > 0 {
			partners = "  (cross-check partners: " + join(rp, ", ") + ")"
		}
		l.say("  point   %s/%s  %s%s", p.scrPath, show(get(pt, "name")), show(get(pt, "type")), partners)
		for _, s := range list(orDefault(get(pt, "set"), []any{})) {
			l.say("  set     %s.%s = %s (%s)", show(get(pt, "name")), show(get(s, "slot")), show(get(s, "value")), show(get(s, "value_type")))
		}
	}
	links := list(get(p.spec, "links"))
	l.say("  links (one n4_create_link batch of %d):", len(links))
	for _, lk := range links {
		l.say("    %s/%s.%s -> %s.%s", p.scrPath, show(get(lk, "from")), show(orDefault(get(lk, "from_slot"), "out")),
			show(get(lk, "to")), show(get(lk, "to_slot")))
	}
	scope := ord(p.scrPath)
	for _, t := range p.targets {
		scope += " " + ord(t)
	}
	l.say("write scope: %s", scope)
	l.say("state read at the start and the end (n4_list_links depth 2 / n4_navigate depth 1): %s", strings.Join(p.watch, " "))
	l.say("checks:")
	for _, c := range list(orDefault(get(p.spec, "checks"), []any{})) {
		row := fmt.Sprintf("  check   %s: %s %s expect %s", show(get(c, "name")), show(get(c, "method")), show(get(c, "path")),
			tostring(get(c, "expect_status")))
		if get(c, "auth") == false {
			row += " (no credentials)"
		}
		if ej := get(c, "expect_jq"); ej != nil && ej != false {
			row += " and jq " + show(ej)
		}
		l.say("%s", row)
	}
	for _, r := range list(orDefault(get(p.spec, "races"), []any{})) {
		var reqs []string
		for _, rq := range list(get(r, "requests")) {
			reqs = append(reqs, show(get(rq, "method"))+" "+show(get(rq, "path")))
		}
		l.say("  race    %s: %s at once, statuses %s", show(get(r, "name")), strings.Join(reqs, " + "),
			line(sorted(list(get(r, "expect_statuses")))))
	}
	l.say("shape: start state -> fixture up -> checks -> cleanup in a trap (EXIT INT TERM HUP: rollback newest first) -> end state must equal start state")
	l.say("to run for real: --run --station NAME=URL --i-own-this-station NAME --env-file FILE (only a lab or test station)")
	if l.opt.showCalls {
		l.say("fixture calls (n4call --execute; the rollback calls are built from the batch ids the run returns):")
		for _, c := range p.callsUp("NAME") {
			fmt.Fprintf(l.s.Out, "  %s\n", c)
		}
	}
}
