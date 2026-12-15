package verifylive

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// GoDirEnv names the go/ directory whose go-tool.sh makes n4call and mcp-n4 current; toolbelt/verify-live.sh sets it.
const GoDirEnv = "VERIFY_LIVE_GO_DIR"

// Now is the clock of the receipt's time stamp; tests replace it.
var Now = time.Now

// vl is one invocation.
type vl struct {
	s       cli.Stdio
	opt     options
	plan    *plan
	station string
	url     string
	server  []string // the mcp-n4 command line after "--"
}

// Main implements verify-live.sh; its header and BUILD-LOOP.md carry the options and the exit codes.
func Main(args []string, s cli.Stdio) int {
	v := &vl{s: s}
	if code, done := v.parse(args); done {
		return code
	}
	if code := v.prepare(); code != 0 {
		return code
	}
	work, err := os.MkdirTemp(os.Getenv("TMPDIR"), prog+".*")
	if err != nil {
		return v.die(ExitEnv, "cannot make a work dir: %v", err)
	}
	defer os.RemoveAll(work)
	v.say("module %s on station %s (read-only: no write tool is called, the server is started without --allow-writes)",
		v.plan.module, v.station)
	replies, connect := v.runCalls(work, v.plan.calls())
	if connect != "" {
		return v.die(ExitConnect, "connect to %s failed: %s", v.station, connect)
	}
	rows := v.plan.evaluate(replies)
	for _, r := range rows {
		v.out(r.String())
	}
	return v.finish(rows)
}

// finish prints the rows' verdict, writes the receipt and returns the exit code.
func (v *vl) finish(rows []result) int {
	ok, summary := summarize(rows)
	verdict, code := "ok", ExitOK
	if !ok {
		verdict, code = "fail", ExitFail
	}
	v.say("%s", verdict)
	if !v.opt.noReceipt {
		line := receiptLine(Now().UTC().Format(time.RFC3339), v.station, ok, summary)
		file := v.opt.recordFile()
		if err := writeReceipt(file, v.plan.module, line); err != nil {
			v.err("receipt not written: %v", err)
		} else {
			v.say("receipt: %s: %s", file, line)
		}
	}
	return code
}

// goToolBin is `go_tool_bin <go-dir> <tool>` of go/go-tool.sh: the path of the tool made current, or false.
func (v *vl) goToolBin(tool string) (string, bool) {
	dir := v.s.Env(GoDirEnv)
	if dir == "" {
		return "", false
	}
	script := `[ ! -f "$1/go-tool.sh" ] || . "$1/go-tool.sh"; declare -F go_tool_bin >/dev/null && go_tool_bin "$1" "$2"`
	cmd := exec.Command("bash", "-c", script, "go-tool", dir, tool)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.Env = &out, v.s.Err, os.Environ()
	if cmd.Run() != nil {
		return "", false
	}
	return strings.TrimRight(out.String(), "\n"), true
}

// executable is the shell's `[ -x path ]`.
func executable(path string) bool { return syscall.Access(path, 1) == nil }
