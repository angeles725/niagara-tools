package buildmodule

import (
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ProfileRequest asks which parts of one module a build plans (n4-platform/docs/PROFILE-PLAN.md). Planning reads
// the module tree only: no gradle, no distribution, no station and no write.
type ProfileRequest struct {
	Root, Module string   // <module-root>, absolute, and <MOD>: a part is <Root>/<Module>/<Module>-<profile>
	Home, Target string   // the target distribution: niagara_home and its major.minor, carried as given, never read
	Requested    []string // the --profiles names, in order (splitProfiles)
	Explicit     bool     // --profiles has a value; an empty one auto-detects, as no --profiles does
}

// ProfileStatus is how planning ended.
type ProfileStatus int

const (
	ProfilesPlanned ProfileStatus = iota // Selected names at least one part, each with a directory
	ProfilesNone                         // no auto-detected part has sources, or the explicit list is empty
	ProfilesMissing                      // a required part has no directory; Absent[0] is the first one named
)

// ProfilePlan is the outcome of PlanProfiles. The lists keep build (auto) or request (explicit) order.
type ProfilePlan struct {
	Request  ProfileRequest
	Status   ProfileStatus
	Selected []string // the parts gradle builds; nil unless ProfilesPlanned
	Required []string // the parts --profiles names, each of which must have a directory; nil when auto-detected
	Absent   []string // parts without a directory: an auto-detected one is not built, a required one fails the plan
	Scaffold []string // auto-detected parts without both a gradle file and sources: not built, reported
	Unknowns []string // what planning cannot vouch for: "profile <name>" outside autoProfiles, "target" when Target is ""
	Effects  []string // the gradle tasks of Selected (tasks); planned, never applied by planning
}

// PlanProfiles decides which parts a build of r compiles: the required ones as named, else every rt/ux/wb/doc
// directory with a gradle file and sources.
func PlanProfiles(r ProfileRequest) ProfilePlan {
	plan := ProfilePlan{Request: r}
	module := &build{root: r.Root, opt: options{mod: r.Module}} // profileDir and tasks as a run computes them
	var picked []string
	if r.Explicit {
		plan.Required, picked = r.Requested, r.Requested
		for _, p := range r.Requested {
			if !slices.Contains(autoProfiles, p) {
				plan.Unknowns = append(plan.Unknowns, "profile "+p)
			}
			if !lint.IsDir(module.profileDir(p)) {
				plan.Absent = append(plan.Absent, p)
			}
		}
	} else {
		for _, p := range autoProfiles {
			dir := module.profileDir(p)
			switch {
			case !lint.IsDir(dir):
				plan.Absent = append(plan.Absent, p)
			case hasGradleFile(dir) && hasSources(dir):
				picked = append(picked, p)
			default:
				plan.Scaffold = append(plan.Scaffold, p)
			}
		}
	}
	if r.Target == "" {
		plan.Unknowns = append(plan.Unknowns, "target")
	}
	switch {
	case len(picked) == 0:
		plan.Status = ProfilesNone
	case r.Explicit && len(plan.Absent) > 0:
		plan.Status = ProfilesMissing
	default:
		module.profiles = picked
		plan.Status, plan.Selected, plan.Effects = ProfilesPlanned, picked, module.tasks()
	}
	return plan
}
