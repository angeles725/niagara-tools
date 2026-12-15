package verifylive

import (
	"fmt"
	"strings"
)

func (v *vl) out(line string) { fmt.Fprintln(v.s.Out, line) }

// prepare reads and checks everything the run needs before a station is touched: usage first (exit 2), then the
// station, the credentials and the tools (exit 3). It leaves v.plan, v.station, v.url and v.server set.
func (v *vl) prepare() int {
	o := &v.opt
	switch {
	case o.module == "":
		return v.usage("--module NAME is required")
	case !moduleName.MatchString(o.module):
		return v.usage("--module %q is not a module name (letters, digits, '.', '_' and '-')", o.module)
	case !windowSpan.MatchString(o.window):
		return v.usage("--log-window wants a span such as 30m, 6h or 2d, got: %s", o.window)
	}
	if o.station != "" {
		if code := v.station1(); code != 0 {
			return code
		}
	}
	if o.insecure && o.allowInsecure != v.station {
		return v.usage("--insecure-tls needs --allow-insecure-tls-credentials %s: mcp-n4 sends the credentials over a "+
			"connection that does not verify the certificate only when the operator allows it for that station", v.station)
	}
	sp, err := loadSpec(o.spec)
	if err != nil {
		return v.usage("%v", err)
	}
	parts, err := loadParts(o.moduleXMLs, o.jars)
	if err != nil {
		return v.usage("%v", err)
	}
	v.plan = &plan{module: o.module, version: o.version, window: o.window, parts: parts, comps: sp.Components,
		cats: sp.LogCategories}
	return v.environment()
}

func (v *vl) usage(format string, a ...any) int {
	fmt.Fprint(v.s.Err, usageText)
	return v.die(ExitUsage, format, a...)
}

// station1 splits --station NAME=URL and checks both, as mcp-n4 does.
func (v *vl) station1() int {
	name, url, ok := strings.Cut(v.opt.station, "=")
	url = strings.TrimSuffix(url, "/")
	switch {
	case !ok || url == "" || !stationName.MatchString(name):
		return v.usage("--station expects NAME=URL (NAME: letters, digits and underscores), got: %s", v.opt.station)
	case strings.HasPrefix(url, "http://") && !contains(v.opt.serverArgs, "--allow-http-for-tests"):
		return v.usage("station URL must start with https:// (http:// only with --server-arg --allow-http-for-tests): %s",
			url)
	case !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://"):
		return v.usage("station URL must start with https://: %s", url)
	}
	v.station, v.url = name, url
	return 0
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// environment is the exit-3 checks: a station, its credentials in the environment, and the two binaries.
func (v *vl) environment() int {
	o := &v.opt
	if v.station == "" {
		return v.die(ExitEnv, "no station: give --station NAME=URL (a lab or test station you may read)")
	}
	user, pass := o.credPrefix+"_USER", o.credPrefix+"_PASSWORD"
	if v.s.Env(user) == "" || v.s.Env(pass) == "" {
		return v.die(ExitEnv, "no credentials: export %s and %s (the mcp-n4 server reads them from the environment; "+
			"they are never taken from an argument)", user, pass)
	}
	for _, t := range []struct {
		flag *string
		name string
	}{{&o.n4call, "n4call"}, {&o.mcpN4, "mcp-n4"}} {
		if *t.flag == "" {
			path, ok := v.goToolBin(t.name)
			if !ok {
				return v.die(ExitEnv, "%s could not be made current (go/go-tool.sh go_tool_bin failed; see above)", t.name)
			}
			*t.flag = path
		}
		if !executable(*t.flag) {
			return v.die(ExitEnv, "%s is not an executable (--n4call, --mcp-n4)", *t.flag)
		}
	}
	// read-only: no --allow-writes, no --write-scope. --insecure-tls comes with the opt-in the operator gave.
	v.server = []string{o.mcpN4, "--station", v.station + "=" + v.url}
	if o.insecure {
		v.server = append(v.server, "--insecure-tls", v.station, "--allow-insecure-tls-credentials", v.station)
	}
	if o.credPrefix != "MCP_N4" {
		v.server = append(v.server, "--credential-env", o.credPrefix)
	}
	v.server = append(v.server, o.serverArgs...)
	return 0
}
