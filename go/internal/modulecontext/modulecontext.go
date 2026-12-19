// Package modulecontext selects bounded, cited kit evidence for one module request: route the intent, plan the
// evidence the intent needs (minus what the controls exclude), read it from a fixed allowlist of kit sources and fit
// it to a byte budget. The authoritative constraints are always returned, even when the budget cannot hold them.
// It never writes, runs a tool or reads a path the caller names. A corpus lookup (niagara-go) is optional and injected.
package modulecontext

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/livedoctrine"
)

// Selection limits, in bytes.
const (
	DefaultBudget = 4096
	MaxBudget     = 65536
	MaxRequest    = 512
	maxSource     = 256 << 10
	maxExcerpt    = 480
)

// Control is an explicit override that removes pieces the default plan would add.
type Control string

const (
	PXOnly         Control = "px-only"
	ExistingFacade Control = "existing-facade"
)

// Status is the answer of an optional corpus lookup. A miss or an unavailable source never establishes absence.
type Status string

const (
	Hit         Status = "hit"
	Miss        Status = "miss"
	Unavailable Status = "unavailable"
	Conflict    Status = "conflicting_version"
	NotQueried  Status = "not_queried" // an operational request never asks the dashboard corpus
)

// Answer is a corpus lookup result; Versions name the distributions it covers (two or more for a Conflict).
type Answer struct {
	Status   Status
	Versions []string
	Locator  string
}

// Lookup is the optional corpus (for example niagara-go); nil means not configured, reported as unavailable.
type Lookup interface{ Lookup(topic string) Answer }

// Source reads one allowlisted repository-relative file (DirSource is the bounded implementation).
type Source interface {
	ReadFile(rel string) ([]byte, error)
}

// Source errors; any other error is reported as unavailable.
var (
	ErrUnsafeLink = errors.New("symbolic link")
	ErrTooLarge   = errors.New("source too large")
)

const (
	dash   = "build-n4-module-kit/types/dashboard.md"
	quick  = "build-n4-module-kit/quickref/dashboard.md"
	readme = "n4-platform/README.md"
)

// Allowlist is every file the selector may read.
var Allowlist = []string{dash, quick, readme, gradle415, gates, timing, buildState, verifyCard}

// Request is one routed request; Text is never echoed or used as a path.
type Request struct {
	Text     string
	Controls []Control
	Budget   int
}

type Citation struct {
	Source string `json:"source"`
	Line   int    `json:"line"` // 0: unresolved
	Grade  string `json:"grade"`
}

type Constraint struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Citation
}

type Packet struct {
	Need string `json:"need"`
	Citation
	Excerpt string `json:"excerpt"`
	Bytes   int    `json:"bytes"`
	Clipped bool   `json:"clipped"` // the excerpt is cut to maxExcerpt bytes; the cited source holds the rest
}

type Omission struct {
	Need   string `json:"need"`
	Source string `json:"source"`
	Reason string `json:"reason"` // budget, unavailable, unsafe_link, too_large, anchor_missing
}

type Exclusion struct {
	Need   string `json:"need"`
	Reason string `json:"reason"`
}

type Corpus struct {
	Status   Status   `json:"status"`
	Versions []string `json:"versions"`
	Locator  string   `json:"locator"`
}

type Budget struct {
	Unit  string `json:"unit"`
	Limit int    `json:"limit"`
	Used  int    `json:"used"`
}

// Result is the selection; Status is selected (at least one packet), unrouted, insufficient_budget (the constraints
// or no readable excerpt fit), source_unavailable (no excerpt could be read) or usage.
type Result struct {
	Status        string       `json:"status"`
	Intent        *string      `json:"intent"`           // dashboard, operations (only operational topics) or null
	Topics        []string     `json:"topics,omitempty"` // the operational topics, absent when none
	Controls      []Control    `json:"controls"`
	Complete      bool         `json:"complete"`
	Truncated     bool         `json:"truncated"`
	Needs         []string     `json:"needs"`
	Constraints   []Constraint `json:"constraints"`
	Evidence      []Packet     `json:"evidence"`
	Omissions     []Omission   `json:"omissions"`
	Exclusions    []Exclusion  `json:"exclusions"`
	Unknowns      []string     `json:"unknowns"`
	Disagreements []string     `json:"disagreements"`
	Corpus        Corpus       `json:"corpus"`
	Budget        Budget       `json:"budget"`
	Findings      []string     `json:"findings"`
}

// need is one piece of evidence: the first line of source that starts with (heading) or holds anchor, and for a
// line anchor span lines from there (0 or 1: the line alone).
type need struct {
	id, source, anchor string
	span               int
}

var needs = map[string]need{
	"facade":               {"facade", dash, "## rt — the facade (no logic)", 0},
	"facade-contract":      {"facade-contract", dash, "## Facade contract & commissioning links", 0},
	"ux":                   {"ux", dash, "## ux — servlet + SPA", 0},
	"servlet-registration": {"servlet-registration", dash, "self-registers by `getServletName()`", 0},
	"spa-resources":        {"spa-resources", quick, "-ux/src/rc/`", 0},
	"dependencies":         {"dependencies", dash, "**MinimalDash dependency example**", 0},
	"px-rules":             {"px-rules", dash, "**Px rules when PX is the recipe", 0},
	"checks":               {"checks", quick, "## Rules that FAIL", 0},
}

type constraint struct{ id, text, source, anchor string }

// constraints are authoritative: kept whole whatever the budget, with their line when the source resolves.
var constraints = []constraint{
	{"read-only", "Read-only plan: nothing is written, built, deployed or run on a station, and no approval is implied.", readme, "Default the comparison to a read-only plan"},
	{"no-inference", "Never infer real point addresses, writable commands, histories, licenses, credentials or deployment approval.", readme, "Never infer real point addresses"},
	{"facade-no-logic", "Keep control logic out of the facade.", dash, "## rt — the facade (no logic)"},
	{"reuse-first", "Reuse existing components, respect explicit overrides and ask only about material unknowns.", readme, "Reuse existing components"},
}

// Route returns the supported intent a request names, or "" (English or Spanish, no model).
func Route(text string) string {
	for _, w := range words(text) {
		if w == "dashboard" || w == "dashboards" || w == "tablero" || w == "tableros" {
			return "dashboard"
		}
	}
	return ""
}

// phrases are the controls a request may state in words: "PX only", "solo PX", "use the existing facade",
// "usa la fachada existente". A negation is not understood; the flags stay the unambiguous form.
var phrases = []struct {
	pair [2]string
	c    Control
}{
	{[2]string{"px", "only"}, PXOnly}, {[2]string{"only", "px"}, PXOnly}, {[2]string{"solo", "px"}, PXOnly},
	{[2]string{"px", "solo"}, PXOnly}, {[2]string{"solamente", "px"}, PXOnly}, {[2]string{"unicamente", "px"}, PXOnly},
	{[2]string{"existing", "facade"}, ExistingFacade}, {[2]string{"fachada", "existente"}, ExistingFacade},
}

// Controls returns the controls a request states in words, in phrase order.
func Controls(text string) []Control {
	var cs []Control
	w := words(text)
	for _, p := range phrases {
		for i := 0; i+1 < len(w); i++ {
			if w[i] == p.pair[0] && w[i+1] == p.pair[1] && !slices.Contains(cs, p.c) {
				cs = append(cs, p.c)
			}
		}
	}
	return cs
}

// words lowercases text, folds Spanish accents and splits it into ASCII letter runs.
func words(text string) []string {
	return strings.FieldsFunc(fold(text), func(r rune) bool { return r < 'a' || r > 'z' })
}

func fold(text string) string {
	return strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n").Replace(strings.ToLower(text))
}

// plan is the evidence the dashboard intent needs and what the controls exclude, in priority order.
func plan(cs []Control) (ids []string, ex []Exclusion) {
	switch {
	case slices.Contains(cs, PXOnly):
		for _, id := range []string{"facade", "ux", "servlet-registration", "spa-resources", "dependencies"} {
			ex = append(ex, Exclusion{id, "px-only: a PX view needs no facade, servlet, SPA or extra profile"})
		}
		return []string{"px-rules", "checks"}, ex
	case slices.Contains(cs, ExistingFacade):
		ex = append(ex, Exclusion{"facade", "existing-facade: reuse it; no second facade"})
		return []string{"facade-contract", "ux", "servlet-registration", "spa-resources", "dependencies", "checks"}, ex
	}
	return []string{"facade", "ux", "servlet-registration", "spa-resources", "dependencies", "checks"}, nil
}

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

// find returns the 1-based line of the first line starting with (a heading) or holding anchor, and its excerpt: the
// section to the next heading for a heading anchor, span lines otherwise (from shortly before anchor when it lies
// past the cut), at most maxExcerpt bytes; clipped tells whether it was cut.
func find(b []byte, anchor string, span int) (int, string, bool) {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		if strings.HasPrefix(anchor, "#") && !strings.HasPrefix(l, anchor) || !strings.Contains(l, anchor) {
			continue
		}
		end := min(i+max(span, 1), len(lines))
		for strings.HasPrefix(anchor, "#") && end < len(lines) && !strings.HasPrefix(lines[end], "#") {
			end++
		}
		text, cut := strings.TrimRight(strings.Join(lines[i:end], "\n"), "\n"), false
		if at := strings.Index(text, anchor); at+len(anchor) > maxExcerpt {
			start := at - 120
			for !utf8.RuneStart(text[start]) {
				start++
			}
			text, cut = text[start:], true
		}
		return i + 1, clip(text, maxExcerpt), cut || len(text) > maxExcerpt
	}
	return 0, "", false
}

// grade is the evidence grade of a source: live doctrine, a generated page or a reference document.
func grade(rel string, b []byte) string {
	switch {
	case rel == buildState:
		return "historical" // a past build record, never current state or authority
	case livedoctrine.Is(rel):
		return "live-doctrine"
	case bytes.HasPrefix(b, []byte("<!-- GENERATED")):
		return "generated"
	}
	return "reference"
}

// clip cuts s to at most n bytes on a rune boundary.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func appendOnce(l []string, s string) []string {
	for _, x := range l {
		if x == s {
			return l
		}
	}
	return append(l, s)
}
