package n4kit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildmodule"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// planHelp is `n4kit --plan-json --help`; go/cmd/n4kit/PLAN-JSON.md carries it verbatim.
const planHelp = `usage: n4kit --plan-json build <root> <module> [profile ...]

Prints the profile plan of build.sh for <root>/<module> as one n4.result/v1 JSON object on stdout,
diagnostics on stderr. Read-only and offline: it never runs a tool, gradle or a deploy, reads no
environment variable and reads only the module tree below <root>. Profiles: rt, ux, wb, doc (at most
8; none auto-detects). The output never echoes a path or an argument.

Exits (shared classes):
  0  planned          the plan selects at least one profile
  2  usage, rejected  wrong arguments; an invalid module or profile name, <root> not a directory,
                      or a symbolic link where the plan would read the module, a part, src or a
                      gradle file (build.gradle or any visible *.gradle.kts, dangling included)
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

// planModule is a module name the plan accepts: it cannot leave <root> (no separator, no dot).
var planModule = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)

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

// planJSON implements `n4kit --plan-json ...` (args after the flag) through buildmodule.PlanProfiles.
func planJSON(args []string, s cli.Stdio) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(s.Out, planHelp)
		return 0
	}
	r := planResult{Schema: "n4.result/v1", Producer: "n4kit", Revision: revision(), Mode: "plan",
		Unknowns: []string{}, Omissions: planOmissions, Findings: []planFinding{},
		Effects: planEffects{Station: "none", Local: "none", Planned: []string{}, Applied: []string{}}}
	if r.Revision == nil {
		r.Unknowns = append(r.Unknowns, "revision")
	}
	if len(args) == 0 || args[0] != "build" {
		return planEmit(&r, s, planBadUsage, "input.usage", "only `build` can be planned (n4kit --plan-json --help)")
	}
	op := "build"
	r.Operation = &op
	rest := args[1:]
	if len(rest) < 2 || len(rest) > 2+maxPlanProfiles || slices.ContainsFunc(rest, func(a string) bool {
		return strings.HasPrefix(a, "-")
	}) {
		return planEmit(&r, s, planBadUsage, "input.usage", "usage: n4kit --plan-json build <root> <module> [profile ...]")
	}
	req, id, why := planRequest(rest[0], rest[1], rest[2:])
	if id != "" {
		return planEmit(&r, s, planRejected, id, why)
	}
	plan := buildmodule.PlanProfiles(req)
	r.Unknowns = append(r.Unknowns, plan.Unknowns...)
	r.Profiles = &planProfiles{nonNil(plan.Selected), nonNil(plan.Required), nonNil(plan.Absent), nonNil(plan.Scaffold)}
	for _, p := range plan.Scaffold {
		r.Findings = append(r.Findings, planFinding{"profile.scaffold", p})
	}
	r.Effects.PlannedTotal = len(plan.Effects)
	for _, e := range plan.Effects {
		if len(r.Effects.Planned) == maxPlanned {
			r.Truncated = true
			break
		}
		r.Effects.Planned = append(r.Effects.Planned, strings.TrimPrefix(e, ":"+req.Module+"-")) // rt:clean
	}
	switch plan.Status {
	case buildmodule.ProfilesNone:
		return planEmit(&r, s, planNone, "profile.none", "no buildable profile")
	case buildmodule.ProfilesMissing:
		r.Findings = append(r.Findings, planFinding{"profile.missing", plan.Absent[0]})
		return planEmit(&r, s, planMissing, "", "a requested profile has no directory")
	}
	r.Complete = len(r.Unknowns) == 0
	return planEmit(&r, s, planPlanned, "", "")
}

// planRequest validates the inputs; a rejection names a finding ID and a message that echo none of them.
func planRequest(root, module string, profiles []string) (buildmodule.ProfileRequest, string, string) {
	var req buildmodule.ProfileRequest
	if !planModule.MatchString(module) {
		return req, "input.module", "the module name must be letters, digits or _ (at most 64)"
	}
	for _, p := range profiles {
		if !slices.Contains([]string{"rt", "ux", "wb", "doc"}, p) {
			return req, "input.profile", "a profile must be one of rt, ux, wb, doc"
		}
	}
	dir := ""
	if root != "" && len(root) <= maxPlanRoot && !strings.ContainsRune(root, 0) {
		if abs, err := filepath.Abs(root); err == nil {
			dir, _ = filepath.EvalSymlinks(abs)
		}
	}
	if st, err := os.Stat(dir); dir == "" || err != nil || !st.IsDir() {
		return req, "input.root", "<root> is not a readable directory"
	}
	considered := profiles
	if len(profiles) == 0 {
		considered = []string{"rt", "ux", "wb", "doc"}
	}
	paths, parts := []string{filepath.Join(dir, module)}, []string{}
	for _, p := range considered {
		part := filepath.Join(dir, module, module+"-"+p)
		parts = append(parts, part)
		paths = append(paths, part, part+"/src", part+"/build.gradle", part+"/build.gradle.kts")
	}
	for _, p := range paths {
		if st, err := os.Lstat(p); err == nil && st.Mode()&os.ModeSymlink != 0 {
			return req, "input.unsafe-link", "a symbolic link where the plan reads the module tree"
		}
	}
	// Every gradle entry buildmodule.hasGradleFile accepts: a visible *.gradle.kts of any name, linked or dangling.
	for _, part := range parts { // no part is a link here, so this lists only entries below <root>
		entries, _ := os.ReadDir(part)
		for _, e := range entries {
			if e.Type()&os.ModeSymlink != 0 && strings.HasSuffix(e.Name(), ".gradle.kts") && !strings.HasPrefix(e.Name(), ".") {
				return req, "input.unsafe-link", "a symbolic link where the plan reads the module tree"
			}
		}
	}
	req = buildmodule.ProfileRequest{Root: dir, Module: module, Requested: profiles, Explicit: len(profiles) > 0}
	return req, "", ""
}

// planEmit finishes r with status and its shared exit, writes it and the diagnostic, and returns the exit.
func planEmit(r *planResult, s cli.Stdio, st planStatus, id, why string) int {
	r.Status = st
	switch st {
	case planPlanned:
		r.SharedExit = 0
	case planNone, planMissing:
		r.SharedExit = 3
	default:
		r.SharedExit = 2
	}
	if id != "" {
		r.Findings = append(r.Findings, planFinding{ID: id})
	}
	b, err := json.Marshal(r)
	if err != nil { // a fixed shape of strings, ints and bools cannot fail to marshal
		panic(err)
	}
	fmt.Fprintf(s.Out, "%s\n", b)
	if why != "" {
		fmt.Fprintf(s.Err, "n4kit: --plan-json: %s\n", why)
	}
	return r.SharedExit
}

// revision is the VCS revision the binary was built from, or nil when unknown or built from modified sources.
func revision() *string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}
	rev, clean := "", false
	for _, kv := range info.Settings {
		switch kv.Key {
		case "vcs.revision":
			rev = kv.Value
		case "vcs.modified":
			clean = kv.Value == "false"
		}
	}
	if rev == "" || !clean {
		return nil
	}
	return &rev
}

func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}
