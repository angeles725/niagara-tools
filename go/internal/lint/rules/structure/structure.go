// Package structure is lint-structure (toolbelt/lint-structure.sh): the module-structure lint of a
// Niagara N4 source tree. It is a lint.RootRule: it reads the module root's profiles, the files under
// them, the gradle.properties in each parent up to the .git sentinel and those of sibling modules.
package structure

import "github.com/angeles725/niagara-tools/go/internal/lint"

type rule struct{ signingOnly bool }

const signingUsage = "usage: lint-structure.sh --rule L15 <module-root>"

// Configure selects the signing check only for the explicit, single selector. A plain root keeps
// the original full scan, including its human-readable rows.
func (rule) Configure(a lint.Args) (lint.Configured, error) {
	values := a.Values["--rule"]
	if len(values) == 0 {
		return rule{}, nil
	}
	if len(values) != 1 || values[0] != "L15" {
		return nil, &lint.UsageError{Text: signingUsage + "\n"}
	}
	return rule{signingOnly: true}, nil
}

func (rule) ID() string              { return "lint-structure" }
func (rule) Severity() lint.Severity { return lint.Fail }

// CheckRoot runs every check in the bash lint's row order: L10, then L6-L11 per profile, then L18, then L12-L16. A module
// whose MODULE-MAP.md says modularity: strict gets strict L3/L3b (strict.go) in place of the advisory L3.
func (r rule) CheckRoot(root string) ([]lint.Finding, error) {
	s := &scan{root: root, signingOnly: r.signingOnly}
	profiles := s.profiles()
	if len(profiles) == 0 && s.err == nil { // a wrong path, never a clean pass (#351)
		return nil, lint.ErrEmptyRoot
	}
	if s.signingOnly {
		s.pluginPin()
		return s.out, s.err
	}
	s.hostPaths()
	s.types = s.declaredTypes(profiles)
	s.kind = s.declaredKind()
	s.readEmptyParts()
	if s.mode = lint.ModuleMode(root); s.mode == lint.ModularityStrict {
		s.packages = s.modulePackages(profiles)
	}
	for _, p := range profiles {
		s.profile(p)
	}
	s.loginPlacement(profiles)
	s.jdkPin()
	s.siblingHomes()
	s.pluginPin()
	return s.out, s.err
}

// Spec keeps the raw module root (later arguments ignored) unless --rule leads the command.
// In that form the check column, rather than the diagnostic text, identifies the selected rule.
func Spec() lint.Spec {
	return lint.Spec{Root: rule{}, Mode: lint.Raw, Usage: "usage: lint-structure.sh <module-root>", BarePathRow: true,
		Options: []string{"--rule"}, RawOptionUsage: signingUsage,
		EmptyError: lint.EmptyRow{Msg: "no module profiles found (no *-rt/-ux/-wb/-se/-doc or build-file sub-directory: wrong path or not a module root)"}}
}
