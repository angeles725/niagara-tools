package bogaudit

import (
	"strconv"
	"strings"
)

// The restart checks CHECK22-24 (issue #1250, corpus B1481 §1481.2, §1481.4, §1481.7), beside CHECK11: three saved settings decide what equipment
// does after a restart. Each reads the file only and reads a slot absent from it as its code default (false, zero). A WARN or INFO row never
// fails the run.

// fedByOwn is the set of writables (by handle) that hold a link whose source is a component of an own module.
func (a *audit) fedByOwn() map[string]bool {
	fed := map[string]bool{}
	for _, l := range a.g.links {
		if l.container != "" && l.srcH != "" && a.ownComp(l.srcH) != nil {
			fed[l.container] = true
		}
	}
	return fed
}

// restartChecks runs CHECK22, CHECK23 and CHECK24 in that order, each in document order.
func (a *audit) restartChecks() {
	fed := a.fedByOwn()
	a.minOffOnStart(fed)
	a.nrioWriteOnStart(fed)
	a.savedDown()
}

// minOffOnStart is CHECK22: a BooleanWritable fed by an own output with a Min Inactive Time that was set on purpose (non-zero) and Set Min
// Inactive Time On Start false: the memory of the last state is a field, false after a restart, so the first start is not delayed
// (BBooleanWritable.java:1229, :837, :1016-1036). A writable with no minimum time at all is not a row.
func (a *audit) minOffOnStart(fed map[string]bool) {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		if c.simpleType() != "BooleanWritable" || !fed[h] {
			continue
		}
		min, ok := c.value("minInactiveTime")
		if n, err := strconv.ParseInt(strings.TrimSpace(min), 10, 64); !ok || err == nil && n == 0 {
			continue
		}
		if on, _ := c.value("setMinInactiveTimeOnStart"); strings.ToLower(on) != "true" {
			a.emit("CHECK22", "WARN", c.path, "minInactiveTime "+min+" with setMinInactiveTimeOnStart false: the minimum off time is not "+
				"applied at start, so the first start is not delayed (set it true to apply the time at start)")
		}
	}
}

// nrioWriteOnStart is CHECK23: a writable fed by an own output, under an NRIO network, whose tuning policy has Write On Start false: the
// output image restarts at 0 and is sent whole (BNrio16Module.java:906-907, :718-735), so a command that did not change is never put back.
// The policy is the one named by the proxy extension's tuningPolicyName (default defaultPolicy) among the network's policies.
func (a *audit) nrioWriteOnStart(fed map[string]bool) {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		if !c.writable || !fed[h] {
			continue
		}
		net := a.ancestor(c, "NrioNetwork")
		if net == nil {
			continue
		}
		name := "defaultPolicy"
		for _, kid := range a.g.comps.keys {
			if x := a.g.comp(kid); strings.HasPrefix(x.path, c.path+"/") && strings.HasSuffix(x.simpleType(), "ProxyExt") {
				if v, ok := x.value("tuningPolicyName"); ok && v != "" {
					name = v
				}
			}
		}
		for _, ph := range a.g.comps.keys {
			p := a.g.comp(ph)
			if p.simpleType() != "TuningPolicy" || p.name != name || !strings.HasPrefix(p.path, net.path+"/") {
				continue
			}
			if v, ok := p.value("writeOnStart"); ok && strings.ToLower(v) == "false" {
				a.emit("CHECK23", "WARN", c.path, "NRIO proxy on tuning policy '"+name+"' with Write On Start false: the output image restarts at 0 "+
					"and is sent whole, so an unchanged command is never put back and the output goes OFF after a restart (inferred, not run: gap B1481-G2)")
			}
			break
		}
	}
}

// ancestor is the nearest component above c, by path, whose simple type is typ (nil when none).
func (a *audit) ancestor(c *comp, typ string) *comp {
	var best *comp
	for _, h := range a.g.comps.keys {
		if p := a.g.comp(h); p.simpleType() == typ && strings.HasPrefix(c.path, p.path+"/") && (best == nil || len(p.path) > len(best.path)) {
			best = p
		}
	}
	return best
}

// savedDown is CHECK24 (INFO): a component saved with health.down true. After a restart the up write, not the start write, applies to its points
// (BDevice.java:202, :380; BPingHealth.java:96; the composition is inferred, not run: gap B1481-G4).
func (a *audit) savedDown() {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		if v, ok := c.value("health/down"); ok && strings.ToLower(v) == "true" {
			a.emit("CHECK24", "INFO", c.path, "saved as down (health.down true): after a restart the up write, not the start write, applies to "+
				"its points (inferred, not run: gap B1481-G4)")
		}
	}
}
