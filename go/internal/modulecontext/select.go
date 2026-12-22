package modulecontext

import (
	"errors"
	"slices"
	"strings"
)

// The steps of Select, in the order it takes them.

// reader returns the read of one kit source, kept once read; why is the omission reason of a
// source that cannot be read. An unsafe link is also a finding of r.
func reader(r *Result, src Source) func(rel string) (b []byte, why string) {
	files := map[string][]byte{}
	return func(rel string) ([]byte, string) {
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
}

// addConstraints cites the authoritative constraints of the request, whatever the budget.
func addConstraints(r *Result, read func(string) ([]byte, string), isDash, operational bool) {
	cs := constraints // the dashboard set, also on an unrouted request
	if operational {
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
}

// routeNeeds sets the intent of a routed request and the evidence it needs, in priority order.
// It returns the leads: the needs taken before any secondary one.
func routeNeeds(r *Result, isDash bool, ts []string) (leads []string) {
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
	return leads
}

// packEvidence reads the evidence of r.Needs into the budget; short says that the constraints
// alone did not fit it.
func packEvidence(r *Result, read func(string) ([]byte, string), leads []string) (short bool) {
	short, leadCut := r.Budget.Used > r.Budget.Limit, false
	for _, id := range r.Needs {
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
			} else if !slices.Contains(r.Topics, "sign-angeles") && namesSigner(excerpt) {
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
	return short
}

// conclude asks the corpus, for a dashboard only, and settles whether r is complete and its status.
func conclude(r *Result, look Lookup, isDash, short bool) {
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
}
