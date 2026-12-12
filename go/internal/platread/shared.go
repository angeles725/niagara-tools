package platread

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// What station-pull (issue #1169) reuses: the env-file credential, the masked command line, the plat
// executable lookup, the output cleaner and the Java-exception detector.

// Masked is what replaces the password in anything printed.
const Masked = masked

// Cred is the daemon credential read from the env file.
type Cred = cred

// LoadEnv reads and checks the mode-0600 env file at path.
func LoadEnv(path string) (Cred, error) { return loadEnv(path) }

// DefaultEnv is NIAGARA_PLAT_ENV, else ~/.config/niagara-private/lab-platform.env ("" when no home).
func DefaultEnv(s cli.Stdio) string {
	if p := s.Env("NIAGARA_PLAT_ENV"); p != "" {
		return p
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".config", "niagara-private", "lab-platform.env")
	}
	return ""
}

// Conn is the connection part of a plat command line; shown masks the password.
func (c cred) Conn(shown bool) []string {
	pwd := c.password
	if shown {
		pwd = masked
	}
	return []string{"-h:ip:" + c.host, "-p:" + c.port, "-secure", "-noinput", "-usr:" + c.user, "-pwd:" + pwd}
}

// Mask replaces the password in s.
func (c cred) Mask(s string) string { return strings.ReplaceAll(s, c.password, masked) }

// PlatExe is <home>/bin/plat.exe, else <home>/bin/plat.
func PlatExe(home string) string { return call{home: home}.exe() }

// Failure names why plat failed when it exited 0 with a stack trace, or "" when it printed no exception.
func Failure(output string) string { return failure(output) }

// Clean drops the CRs and the NRE boot noise from plat output.
func Clean(output string) string {
	var kept []string
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r", ""), "\n") {
		if !noise.MatchString(line) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// Plat reads its commands from standard input under `plat script` (BPlatformCommandScript, 4.15.6.20
// decompiled: with no -f it reads System.in line by line, rebuilds each line as a command string and parses
// it inside the JVM; "quit" ends it, and -echo, which would print the line, stays off). So the password
// travels on a pipe, not in /proc/<pid>/cmdline (#1181). The script splits a line on single spaces and has no
// quoting, so a space in any argument is refused up front rather than silently splitting it.

// DryCall is what a dry run prints for the plat command args: plat's own argv is only `script`.
func DryCall(args []string) string { return "plat script  # stdin: " + strings.Join(args, " ") }

// Run runs the plat command args (verb first, the credential included) through `plat script` on exe, with
// the command on stdin, and returns plat's combined output with the script's prompts removed.
func (c cred) Run(exe string, args []string) ([]byte, error) {
	for _, a := range args {
		if strings.IndexFunc(a, unicode.IsSpace) >= 0 || strings.ContainsAny(a, "\x00") {
			what := "argument " + c.Mask(a)
			if strings.Contains(a, c.password) {
				what = "the platform password"
			}
			return nil, fmt.Errorf("%s contains whitespace; plat script splits its command on spaces", what)
		}
	}
	cmd := exec.Command(exe, "script")
	cmd.Stdin = strings.NewReader(strings.Join(args, " ") + "\nquit\n")
	out, err := cmd.CombinedOutput()
	return []byte(stripPrompts(string(out))), err
}

// stripPrompts drops what `plat script` prints around the answer: the banner and the "> " prompt, which
// precedes the first output line of each command (a line that is only the prompt goes entirely).
func stripPrompts(out string) string {
	lines := strings.Split(out, "\n")
	kept := lines[:0]
	for _, line := range lines {
		bare := strings.TrimRight(line, "\r")
		text := promptPrefix.ReplaceAllString(bare, "")
		if text == "Type 'quit' to exit, 'help' for instructions" || (strings.TrimSpace(text) == "" && text != bare) {
			continue
		}
		kept = append(kept, promptPrefix.ReplaceAllString(line, ""))
	}
	return strings.Join(kept, "\n")
}

var promptPrefix = regexp.MustCompile(`^(> ?)+`)
