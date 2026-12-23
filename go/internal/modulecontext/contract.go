package modulecontext

import "errors"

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
	Module   string // module root for the type facts; empty: none
	IndexDir string // the type index directory (typeindex.Dir)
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
	Types         []string     `json:"types,omitempty"` // type facts of Request.Module, outside Budget
}
