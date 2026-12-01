package writeops

import (
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// userArgs are the arguments of n4_create_user, checked. There is no argument that holds the
// password: only the name of its source.
type userArgs struct {
	name, fullName, scheme string
	roles                  []string // role ids, each once, in the order given
	enabled, login         bool
	source                 pwSource
}

func parseUserArgs(args *pyjson.Object) (userArgs, error) {
	a := userArgs{enabled: true, scheme: defaultScheme}
	nameArg, _ := args.Get("name")
	name, err := plan.Name("name", nameArg)
	if err != nil {
		return a, err
	}
	a.name = name
	if v, given := args.Get("roles"); given && v != nil {
		list, ok := v.([]any)
		if !ok {
			return a, plan.ToolError(msgUserRoles)
		}
		seen := map[string]bool{}
		for _, item := range list {
			id, ok := item.(string)
			if !ok || strings.TrimSpace(id) == "" || strings.ContainsAny(id, ",\x00") {
				return a, plan.ToolError(msgUserRoles)
			}
			if !seen[id] {
				seen[id] = true
				a.roles = append(a.roles, id)
			}
		}
	}
	a.fullName = str(args, "full_name")
	if v, given := args.Get("enabled"); given {
		a.enabled = pyjson.Truthy(v)
	}
	if v, given := args.Get("login_check"); given {
		a.login = pyjson.Truthy(v)
	}
	if v, given := args.Get("authentication_scheme"); given {
		if a.scheme, err = plan.Name("authentication_scheme", v); err != nil {
			return a, err
		}
	}
	envName, fileName := str(args, "password_env"), str(args, "password_file")
	switch {
	case (envName != "") == (fileName != ""): // both, or neither
		return a, plan.ToolError(msgUserSources)
	case envName != "":
		a.source = pwSource{"env", envName}
	default:
		a.source = pwSource{"file", fileName}
	}
	return a, nil
}

// sortedCopy is ids sorted, for comparing role lists.
func sortedCopy(ids []string) []string {
	out := append([]string{}, ids...)
	sort.Strings(out)
	return out
}
