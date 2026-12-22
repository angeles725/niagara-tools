// Package modulecontext selects bounded, cited kit evidence for one module request: route the intent, plan the
// evidence the intent needs (minus what the controls exclude), read it from a fixed allowlist of kit sources and fit
// it to a byte budget. The authoritative constraints are always returned, even when the budget cannot hold them.
// It never writes or runs a tool; the one caller-named path it reads is Request.Module, for the type facts of
// typefacts.go. A corpus lookup (niagara-go) is optional and injected.
package modulecontext

import "slices"

// Select routes req, plans and reads the evidence from src (nil: no kit sources) and asks look (nil: none).
func Select(req Request, src Source, look Lookup) Result {
	r := Usage()
	for _, c := range append(slices.Clone(req.Controls), Controls(req.Text)...) { // flags, then the words
		if !slices.Contains(r.Controls, c) {
			r.Controls = append(r.Controls, c)
		}
	}
	r.Budget.Limit = req.Budget
	read := reader(&r, src)
	if req.Module != "" { // its own bound: it takes nothing from the budget or the ranking
		r.Types = typeFacts(req)
	}
	isDash, ts := Route(req.Text) != "", Topics(req.Text)
	addConstraints(&r, read, isDash, len(ts) > 0)
	if !isDash && len(ts) == 0 {
		r.Status = "unrouted"
		return r
	}
	leads := routeNeeds(&r, isDash, ts)
	short := packEvidence(&r, read, leads)
	conclude(&r, look, isDash, short)
	return r
}

// Usage is an empty result for a rejected request.
func Usage() Result {
	return Result{Status: "usage", Controls: []Control{}, Needs: []string{}, Constraints: []Constraint{},
		Evidence: []Packet{}, Omissions: []Omission{}, Exclusions: []Exclusion{}, Unknowns: []string{},
		Disagreements: []string{}, Corpus: Corpus{Status: Unavailable, Versions: []string{}},
		Budget: Budget{Unit: "bytes"}, Findings: []string{}}
}

// corpus asks look and bounds what it returns.
func corpus(look Lookup) Corpus {
	c := Corpus{Status: Unavailable, Versions: []string{}}
	if look == nil {
		return c
	}
	a := look.Lookup("dashboard")
	switch a.Status {
	case Hit, Miss, Conflict:
		c.Status = a.Status
	}
	for _, v := range a.Versions {
		if len(c.Versions) < 4 {
			c.Versions = append(c.Versions, clip(v, 32))
		}
	}
	if c.Status == Hit || c.Status == Conflict {
		c.Locator = clip(a.Locator, 160)
	}
	return c
}
