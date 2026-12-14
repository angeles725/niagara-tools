package livewrite

import (
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var stationName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// target is what a real run was given, once every refusal passed.
type target struct {
	station, url, user, pass string
}

// refusals are the checks of a real run, in order; nothing is touched until all of them pass. code is 0 when they do.
func (l *lwc) refusals() (t target, code int) {
	o := &l.opt
	switch {
	case o.station == "":
		return t, l.die(ExitUsage, "--run needs --station NAME=URL")
	case !strings.Contains(o.station, "="):
		return t, l.die(ExitUsage, "--station expects NAME=URL, got: %s", o.station)
	}
	name, rest, _ := strings.Cut(o.station, "=")
	t.station, t.url = name, strings.TrimSuffix(rest, "/")
	if !stationName.MatchString(t.station) {
		return t, l.die(ExitUsage, "station name must be letters, digits and underscores: %s", t.station)
	}
	if t.url == "" {
		return t, l.die(ExitUsage, "--station expects NAME=URL, got: %s", o.station)
	}
	if o.own != t.station {
		if o.own == "" {
			l.err("refused: %s is not confirmed as a lab or test station. The kit has no lab-target marker for stations, so a real run", t.station)
			l.err("needs --i-own-this-station %s, your statement that this station may be changed and rolled back.", t.station)
		} else {
			l.err("refused: --i-own-this-station names %s but the station is %s. Nothing was touched.", o.own, t.station)
		}
		return t, ExitRefused
	}
	if code := l.checkURL(t.url); code != 0 {
		return t, code
	}
	if t.user, t.pass, code = l.readCredentials(); code != 0 {
		return t, code
	}
	u, p := o.credPrefix+"_USER", o.credPrefix+"_PASSWORD"
	if l.s.Env(u) == "" || l.s.Env(p) == "" {
		return t, l.die(ExitEnv, "the server's credentials are not set: export %s and %s (the mcp-n4 server reads them from the environment)", u, p)
	}
	if code := l.resolveTools(); code != 0 {
		return t, code
	}
	for _, bin := range []string{o.n4call, o.mcpN4} {
		if !executable(bin) {
			return t, l.die(ExitEnv, "%s is not an executable (--n4call, --mcp-n4)", bin)
		}
	}
	if _, err := exec.LookPath(o.curl); err != nil {
		return t, l.die(ExitEnv, "%s is not on PATH", o.curl)
	}
	return t, 0
}

func (l *lwc) checkURL(url string) int {
	switch {
	case strings.HasPrefix(url, "https://"):
	case strings.HasPrefix(url, "http://"):
		for _, a := range l.opt.serverArgs {
			if a == "--allow-http-for-tests" {
				return 0
			}
		}
		return l.die(ExitUsage, "station URL must start with https:// (http:// only with --server-arg --allow-http-for-tests): %s", url)
	default:
		return l.die(ExitUsage, "station URL must start with https://: %s", url)
	}
	return 0
}

// readCredentials reads N4_PROBE_USER and N4_PROBE_PASSWORD of the env file, which must be readable by its owner only.
func (l *lwc) readCredentials() (user, pass string, code int) {
	f := l.opt.envFile
	if f == "" {
		return "", "", l.die(ExitUsage, "--run needs --env-file FILE (N4_PROBE_USER and N4_PROBE_PASSWORD for the API checks)")
	}
	st, err := os.Stat(f)
	if err != nil || !st.Mode().IsRegular() || !readable(f) {
		return "", "", l.die(ExitEnv, "env file not readable: %s", f)
	}
	if mode := statMode(st); mode&0o077 != 0 {
		return "", "", l.die(ExitEnv, "env file %s has mode %o; it holds a password, so make it 0600 (chmod 600)", f, mode)
	}
	data, _ := os.ReadFile(f)
	user, pass = envValue(string(data), "N4_PROBE_USER"), envValue(string(data), "N4_PROBE_PASSWORD")
	if user == "" || pass == "" {
		return "", "", l.die(ExitEnv, "env file %s has no N4_PROBE_USER and N4_PROBE_PASSWORD", f)
	}
	return user, pass, 0
}

// statMode is the mode `stat -c %a` prints: the permission bits and the setuid, setgid and sticky bits.
func statMode(st fs.FileInfo) uint32 {
	m := uint32(st.Mode().Perm())
	for bit, mask := range map[fs.FileMode]uint32{fs.ModeSetuid: 0o4000, fs.ModeSetgid: 0o2000, fs.ModeSticky: 0o1000} {
		if st.Mode()&bit != 0 {
			m |= mask
		}
	}
	return m
}

var (
	single = regexp.MustCompile(`^'(.*)'$`)
	double = regexp.MustCompile(`^"(.*)"$`)
)

// envValue is the value of KEY=VALUE (optionally `export KEY=VALUE`) in text: the last line wins, one pair of quotes
// is removed.
func envValue(text, key string) string {
	re := regexp.MustCompile(`^[[:space:]]*(export[[:space:]]+)?` + regexp.QuoteMeta(key) + `=(.*)$`)
	value := ""
	for _, ln := range strings.Split(text, "\n") {
		if m := re.FindStringSubmatch(ln); m != nil {
			value = m[2]
		}
	}
	value = single.ReplaceAllString(value, "$1")
	return double.ReplaceAllString(value, "$1")
}
