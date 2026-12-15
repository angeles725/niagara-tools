package postpermission

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// Handler reports whether d serves a request, an RPC or an action invoked with a Context: a method that has a caller
// whose permission the code can test. lint-platform-call judges the host calls of such a method.
func Handler(d javasrc.Decl, toks []javasrc.Token) bool { return handler(d, toks) }

// Guard reports whether toks[k] is the name of a permission check that is called there: checkInvoke, checkWrite,
// getPermissionsFor, canInvoke, hasOperatorInvoke, hasAdminInvoke, or check( / has( naming an invoke or write
// permission.
func Guard(toks []javasrc.Token, k int) bool {
	if toks[k].Kind != javasrc.TokIdent || k+1 >= len(toks) || toks[k+1].Text != "(" {
		return false
	}
	if guards[toks[k].Text] {
		return true
	}
	args, _ := arguments(toks, k+1)
	return permissionArgGuards[toks[k].Text] && namesStrongPermission(args)
}
