package n4kit

// planHelp is `n4kit --plan-json --help`; n4-platform/docs/PLAN-JSON.md carries it verbatim.
const planHelp = `usage: n4kit --plan-json build <root> <module> [profile ...]

Prints the profile plan of build.sh for <root>/<module> as one n4.result/v1 JSON object on stdout,
diagnostics on stderr. Read-only and offline: it never runs a tool, gradle or a deploy, reads no
environment variable and reads only the module tree below <root>. Profiles: rt, ux, wb, doc (at most
8; none auto-detects). The output never echoes a path or an argument.

Exits (shared classes):
  0  planned          the plan selects at least one profile
  2  usage, rejected  wrong arguments; an invalid module or profile name, <root> not a directory,
                      a part that cannot be read, or a symbolic link where the plan would read the
                      module, a part, src or a gradle file (build.gradle or any visible *.gradle.kts,
                      dangling included)
  3  no_profile, missing_profile   build.sh would stop before gradle (its exit 10)

Fields: schema, producer, revision (null when unknown), operation, mode "plan", status, rawExit
(null: no tool ran), sharedExit, complete (false while anything is unknown), truncated, target
(null: never given), profiles, unknowns, omissions (checks a build runs and the plan does not),
effects {station, local, planned, plannedTotal, applied}, findings [{id, profile}].
`

const (
	maxPlanProfiles = 8
	maxPlanRoot     = 4096
	maxPlanned      = 16 // planned effects listed; plannedTotal and truncated tell the rest
)

// planStatus is how a --plan-json request ended.
type planStatus string

const (
	planPlanned  planStatus = "planned"
	planNone     planStatus = "no_profile"
	planMissing  planStatus = "missing_profile"
	planRejected planStatus = "rejected"
	planBadUsage planStatus = "usage"
)

// planOmissions are what build.sh checks and the plan does not.
var planOmissions = []string{"preflight", "toolchain", "gradle", "verify-gate", "report", "drift", "signing"}

type planFinding struct {
	ID      string `json:"id"`
	Profile string `json:"profile,omitempty"`
}

type planProfiles struct {
	Selected []string `json:"selected"`
	Required []string `json:"required"`
	Absent   []string `json:"absent"`
	Scaffold []string `json:"scaffold"`
}

type planEffects struct {
	Station      string   `json:"station"`
	Local        string   `json:"local"`
	Planned      []string `json:"planned"`
	PlannedTotal int      `json:"plannedTotal"`
	Applied      []string `json:"applied"`
}

type planResult struct {
	Schema     string        `json:"schema"`
	Producer   string        `json:"producer"`
	Revision   *string       `json:"revision"`
	Operation  *string       `json:"operation"`
	Mode       string        `json:"mode"`
	Status     planStatus    `json:"status"`
	RawExit    *int          `json:"rawExit"`
	SharedExit int           `json:"sharedExit"`
	Complete   bool          `json:"complete"`
	Truncated  bool          `json:"truncated"`
	Target     *string       `json:"target"`
	Profiles   *planProfiles `json:"profiles"`
	Unknowns   []string      `json:"unknowns"`
	Omissions  []string      `json:"omissions"`
	Effects    planEffects   `json:"effects"`
	Findings   []planFinding `json:"findings"`
}
