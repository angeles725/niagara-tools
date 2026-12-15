package runtimelab

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	stationName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	labWord     = regexp.MustCompile(`(?i)lab|test|prueba`)
)

// labStation is true for a station name that says it is a lab or test station.
func labStation(name string) bool { return labWord.MatchString(name) }

// refusals are the checks of a real run, in order; nothing is started until all of them pass. code is 0 when they do.
func (r *run) refusals() int {
	o := r.o
	switch {
	case o.station == "":
		return r.die(ExitUsage, "--run needs --station NAME")
	case !stationName.MatchString(o.station):
		return r.die(ExitUsage, "station name must be letters, digits and underscores: %s", o.station)
	case o.url == "":
		return r.die(ExitUsage, "--run needs --url URL (the station's https address)")
	case !strings.HasPrefix(o.url, "https://") && !(strings.HasPrefix(o.url, "http://") && r.allowHTTP()):
		return r.die(ExitUsage, "station URL must start with https:// (http:// only with --server-arg "+
			"--allow-http-for-tests): %s", o.url)
	case !o.confirm:
		return r.die(ExitRefused, "refused: a real run needs --i-understand-this-writes (it writes slots of %s and "+
			"creates and removes components there). Nothing was touched.", o.station)
	case !labStation(o.station) && !o.allowStation:
		return r.die(ExitRefused, "refused: station %s does not look like a lab station (its name has no lab, test "+
			"or prueba). Give --allow-station only for a station that may be changed. Nothing was touched.", o.station)
	}
	for _, p := range r.prefixes() {
		if r.s.Env(p+"_USER") == "" || r.s.Env(p+"_PASSWORD") == "" {
			return r.die(ExitEnv, "the server's credentials are not set: export %s_USER and %s_PASSWORD", p, p)
		}
	}
	return r.binaries()
}

// prefixes are the credential prefixes this run uses: one, or two with --credential-env-b.
func (r *run) prefixes() []string {
	if r.o.credB != "" {
		return []string{r.o.credA, r.o.credB}
	}
	return []string{r.o.credA}
}

func (r *run) allowHTTP() bool {
	for _, a := range r.o.serverArgs {
		if a == "--allow-http-for-tests" {
			return true
		}
	}
	return false
}

// binaries checks the two tools the run starts: n4call and the mcp-n4 server.
func (r *run) binaries() int {
	for _, b := range []struct{ name, path string }{{"--n4call", r.o.n4call}, {"--mcp-n4", r.o.mcpN4}} {
		st, err := os.Stat(b.path)
		if b.path == "" || err != nil || st.IsDir() || st.Mode()&0o111 == 0 {
			return r.die(ExitEnv, "%s is not an executable file: %q (build them: cd go && go build -o bin/ "+
				"./cmd/n4call ./cmd/mcp-n4)", b.name, b.path)
		}
	}
	return 0
}

// die prints one stderr line and returns code.
func (r *run) die(code int, format string, a ...any) int {
	fmt.Fprintf(r.s.Err, prog+": "+format+"\n", a...)
	return code
}
