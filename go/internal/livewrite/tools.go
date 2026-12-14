package livewrite

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// GoDirEnv names the go/ directory whose go-tool.sh makes the binaries current; toolbelt/live-write-check.sh sets it.
const GoDirEnv = "LWC_GO_DIR"

// goToolBin is `go_tool_bin <go-dir> <tool>` of go/go-tool.sh: the path of the tool made current, or false.
// go-tool.sh is sourced by bash, so a failed build prints its own message on stderr.
func (l *lwc) goToolBin(tool string) (string, bool) {
	dir := l.s.Env(GoDirEnv)
	if dir == "" {
		return "", false
	}
	script := `[ ! -f "$1/go-tool.sh" ] || . "$1/go-tool.sh"; declare -F go_tool_bin >/dev/null && go_tool_bin "$1" "$2"`
	cmd := exec.Command("bash", "-c", script, "go-tool", dir, tool)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.Env = &out, l.s.Err, os.Environ()
	if cmd.Run() != nil {
		return "", false
	}
	return strings.TrimRight(out.String(), "\n"), true
}

// resolveTools makes n4call and mcp-n4 current when no flag names them: a dry run only notes a failure, a real run
// is exit 3.
func (l *lwc) resolveTools() int {
	for _, t := range []struct {
		flag *string
		name string
	}{{&l.opt.n4call, "n4call"}, {&l.opt.mcpN4, "mcp-n4"}} {
		if *t.flag != "" {
			continue
		}
		if path, ok := l.goToolBin(t.name); ok {
			*t.flag = path
			continue
		}
		if l.opt.run {
			return l.die(ExitEnv, "%s could not be made current (go/go-tool.sh go_tool_bin failed; see above)", t.name)
		}
		l.err("note: %s could not be made current (the plan below does not need it)", t.name)
	}
	return 0
}

// executable is the shell's `[ -x path ]`.
func executable(path string) bool { return syscall.Access(path, 1) == nil }
