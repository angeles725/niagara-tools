// Package modulecontext selects bounded, cited kit evidence for one module request: route the intent, plan the
// evidence the intent needs (minus what the controls exclude), read it from a fixed allowlist of kit sources and fit
// it to a byte budget. The authoritative constraints are always returned, even when the budget cannot hold them.
// It never writes or runs a tool; the one caller-named path it reads is Request.Module, for the type facts of
// typefacts.go. A corpus lookup (niagara-go) is optional and injected.
package modulecontext

import (
	"errors"
	"slices"
	"strings"
)

// Select routes req, plans and reads the evidence from src (nil: no kit sources) and asks look (nil: none).
func Select(req Request, src Source, look Lookup) Result {
	r := Usage()
	for _, c := range append(slices.Clone(req.Controls), Controls(req.Text)...) { // flags, then the words
		if !slices.Contains(r.Controls, c) {
			r.Controls = append(r.Controls, c)
		}
	}
	r.Budget.Limit = req.Budget
	files := map[string][]byte{}
	read := func(rel string) ([]byte, string) {
		if b, ok := files[rel]; ok {
			return b, ""
		}
		var err error = errors.New("no source")
		var b []byte
		if src != nil {
			b, err = src.ReadFile(rel)
		}
		switch {
		case err == nil:
			files[rel] = b
			return b, ""
		case errors.Is(err, ErrUnsafeLink):
			r.Findings = appendOnce(r.Findings, "source.unsafe-link")
			return nil, "unsafe_link"
		case errors.Is(err, ErrTooLarge):
			return nil, "too_large"
		}
		return nil, "unavailable"
	}
	if req.Module != "" { // its own bound: it takes nothing from the budget or the ranking
		r.Types = typeFacts(req)
	}
	isDash, ts := Route(req.Text) != "", Topics(req.Text)
	cs := constraints // the dashboard set, also on an unrouted request
	if len(ts) > 0 {
		if !isDash { // no UI constraint on an operational request
			cs = slices.DeleteFunc(slices.Clone(cs), func(c constraint) bool { return c.id == "facade-no-logic" })
		}
		cs = append(slices.Clone(cs), opsConstraints...)
	}
	for _, c := range cs {
		k := Constraint{ID: c.id, Text: c.text, Citation: Citation{Source: c.source, Grade: grade(c.source, nil)}}
		if b, _ := read(c.source); b != nil {
			k.Line, _, _ = find(b, c.anchor, 1)
			k.Grade = grade(c.source, b)
		}
		if k.Line == 0 {
			r.Findings = appendOnce(r.Findings, "constraint.unresolved")
		}
		r.Constraints = append(r.Constraints, k)
		r.Budget.Used += len(k.Text)
	}
	if !isDash && len(ts) == 0 {
		r.Status = "unrouted"
		return r
	}
	intent, ids := "operations", []string{}
	if isDash {
		var ex []Exclusion
		intent = "dashboard"
		ids, ex = plan(r.Controls)
		r.Exclusions = append(r.Exclusions, ex...)
		r.Unknowns = append(r.Unknowns, "target-distribution", "operator-writes", "existing-module")
		if !slices.Contains(r.Controls, PXOnly) {
			r.Unknowns = append(r.Unknowns, "ui-profile")
		}
	}
	r.Intent, r.Topics = &intent, ts
	opIDs, leads, opUnknowns := operations(ts)
	for _, id := range opIDs {
		ids = appendOnce(ids, id)
	}
	for _, u := range opUnknowns {
		r.Unknowns = appendOnce(r.Unknowns, u)
	}
	r.Needs = ids
	short, leadCut := r.Budget.Used > r.Budget.Limit, false
	for _, id := range ids {
		n, ok := needs[id]
		if !ok {
			n = opsNeeds[id]
		}
		if short || leadCut && !ok && !slices.Contains(leads, id) { // secondary evidence waits for every lead
			r.Omissions = append(r.Omissions, Omission{id, n.source, "budget"})
			continue
		}
		b, why := read(n.source)
		line, excerpt, clipped := 0, "", false
		if b != nil {
			if line, excerpt, clipped = find(b, n.anchor, n.span); line == 0 {
				why = "anchor_missing"
			} else if !slices.Contains(ts, "sign-angeles") && namesSigner(excerpt) {
				why = "withheld" // the historical signer is shown only to a request that names it
			}
		}
		switch {
		case why != "":
			r.Omissions = append(r.Omissions, Omission{id, n.source, why})
		case r.Budget.Used+len(excerpt) > r.Budget.Limit:
			leadCut = leadCut || slices.Contains(leads, id)
			r.Omissions = append(r.Omissions, Omission{id, n.source, "budget"})
		default:
			r.Budget.Used += len(excerpt)
			r.Truncated = r.Truncated || clipped
			r.Evidence = append(r.Evidence, Packet{id, Citation{n.source, line, grade(n.source, b)}, excerpt, len(excerpt), clipped})
		}
	}
	for _, o := range r.Omissions {
		r.Truncated = r.Truncated || o.Reason == "budget"
	}
	r.Corpus = Corpus{Status: NotQueried, Versions: []string{}}
	if isDash {
		r.Corpus = corpus(look)
	}
	switch r.Corpus.Status {
	case Hit, NotQueried:
	case Conflict:
		r.Disagreements = append(r.Disagreements, "corpus versions disagree: "+strings.Join(r.Corpus.Versions, ", "))
	default:
		r.Unknowns = append(r.Unknowns, "corpus."+string(r.Corpus.Status))
	}
	r.Complete = len(r.Omissions) == 0 && (r.Corpus.Status == Hit || !isDash) && len(r.Findings) == 0
	// Zero packets is never a success: the budget failed if a readable excerpt did not fit, the sources otherwise.
	switch {
	case short || len(r.Evidence) == 0 && slices.ContainsFunc(r.Omissions, func(o Omission) bool { return o.Reason == "budget" }):
		r.Status = "insufficient_budget"
	case len(r.Evidence) == 0:
		r.Status = "source_unavailable"
	default:
		r.Status = "selected"
	}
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
