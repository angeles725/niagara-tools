package plan

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// checkScope is the scope step of a write: the tool's own rule when it has one, else every ORD it
// lists under a prefix, and at least one prefix configured when it lists none (whole-station or
// journal-driven writes).
func checkScope(impl Impl, scope *ord.Scope, args *pyjson.Object) error {
	if impl.ScopeCheck != nil {
		return impl.ScopeCheck(scope, args)
	}
	ords := impl.ScopeOrds(args)
	for _, o := range ords {
		if err := scope.Check(o); err != nil {
			return err
		}
	}
	if len(ords) == 0 {
		return scope.RequireAny()
	}
	return nil
}
