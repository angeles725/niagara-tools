package apiinventory

import (
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/deprecatedapi"
)

// depRule is lint-deprecated-api, whose Configure and CheckRoot do the work: api-inventory reads the same lists the same way.
func depRule() lint.Configured { return deprecatedapi.Spec().Root }

// deprecated is the rows of lint-deprecated-api for the module root, split into the uses of the target version (its FAIL rows) and
// of the next one (its WARN rows); with no --version there are none.
func (r rule) deprecated(root string) (dep depRows, err error) {
	if r.dep == nil {
		return dep, nil
	}
	rows, err := r.dep.CheckRoot(root)
	if err != nil {
		return dep, err
	}
	for _, f := range rows {
		switch f.Severity {
		case lint.Fail:
			dep.target = append(dep.target, f)
		case lint.Warn:
			dep.next = append(dep.next, f)
		}
	}
	return dep, nil
}

type depRows struct{ target, next []lint.Finding }
