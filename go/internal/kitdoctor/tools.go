package kitdoctor

import (
	"fmt"
	"os"
	"strings"
)

const toolbelt = "build-n4-module-kit/toolbelt/"

// checkJava reuses preflight's jdk8 row (JDK 8 under --jvm-dir, then JAVA_HOME). preflight judges a gradle
// build too, so it is pointed at an empty scratch directory and only its jdk8 row is read.
func checkJava(h Host) Row {
	const id, name = "java8", "Java 8 toolchain"
	dir, err := os.MkdirTemp("", "kit-doctor-")
	if err != nil {
		return Row{ID: id, Check: name, Status: Fail, Detail: "no scratch directory: " + clean(err.Error())}
	}
	defer os.RemoveAll(dir)
	var args []string
	if h.JvmDir != "" {
		args = append(args, "--jvm-dir", h.JvmDir)
	}
	r := h.script(toolbelt+"preflight.sh", append(args, dir, dir)...)
	for _, s := range []Status{Pass, Fail} {
		for _, row := range statusRows(r.Out, string(s)) {
			if rest, ok := strings.CutPrefix(row, "jdk8 "); ok && r.Err == nil {
				fix := ""
				if s == Fail {
					fix = "install a JDK 8, then set JAVA_HOME to it or pass --jvm-dir <dir> (build-verify.md)"
				}
				return Row{ID: id, Check: name, Status: s, Detail: clean(rest), Fix: fix}
			}
		}
	}
	return didNotRun(id, name, "preflight.sh", r)
}

// checkDisk maps host-budget: its WARN and FAIL rows (disk use, the Go build cache, pids) become the detail.
func checkDisk(h Host) Row {
	const id, name = "disk-gocache", "Disk and GOCACHE budget"
	fix := "scripts/gocache-trim.sh trims the Go build cache; free space on the mount the row names"
	r := h.script(toolbelt + "host-budget.sh")
	if r.Err != nil || r.Exit > 1 || r.Exit < 0 {
		row := didNotRun(id, name, "host-budget.sh", r)
		row.Fix = fix + "; or run host-budget.sh by hand"
		return row
	}
	if bad := statusRows(r.Out, "FAIL", "WARN"); len(bad) > 0 {
		st := Warn
		if r.Exit == 1 {
			st = Fail
		}
		return Row{ID: id, Check: name, Status: st, Detail: clean(strings.Join(bad, "; ")), Fix: fix}
	}
	rows := statusRows(r.Out, "PASS")
	var keep []string
	for _, row := range rows {
		if strings.HasPrefix(row, "gocache") || strings.HasPrefix(row, "disk:") {
			keep = append(keep, row)
		}
	}
	detail := fmt.Sprintf("%d host-budget rows PASS", len(rows))
	if len(keep) > 0 {
		detail += ": " + strings.Join(keep, "; ")
	}
	return Row{ID: id, Check: name, Status: Pass, Detail: clean(detail)}
}

// checkHooks maps `install-hooks.sh --check`: 0 matches, 1 something is missing or different (one line each).
func checkHooks(h Host) Row {
	const id, name = "git-hooks", "Git hooks"
	fix := "scripts/install-hooks.sh (opt in) or scripts/install-hooks.sh --ensure (repair)"
	r := h.script("scripts/install-hooks.sh", "--check")
	first := strings.SplitN(strings.TrimSpace(r.Out), "\n", 2)[0]
	switch {
	case r.Err == nil && r.Exit == 0:
		return Row{ID: id, Check: name, Status: Pass, Detail: "core.hooksPath and the kit's git config keys match"}
	case r.Err == nil && r.Exit == 1 && first != "":
		if n := strings.Count(strings.TrimSpace(r.Out), "\n"); n > 0 {
			first += fmt.Sprintf(" (+%d more)", n)
		}
		return Row{ID: id, Check: name, Status: Fail, Detail: clean(first), Fix: fix}
	case r.Err == nil && r.Exit == 2:
		return Row{ID: id, Check: name, Status: Warn, Detail: clean("the kit is not a git clone: " + first),
			Fix: "the hooks apply to a git clone: " + fix}
	}
	return didNotRun(id, name, "install-hooks.sh", r)
}

// checkSkills maps `check-skill-drift.sh --all`: every installed copy must match the tracked launcher.
func checkSkills(h Host) Row {
	const id, name = "skills-drift", "Skills drift"
	fix := "scripts/install-skill.sh --force (installs the tracked launcher; the check never writes)"
	r := h.script("scripts/check-skill-drift.sh", "--all")
	if r.Err != nil || r.Exit > 1 || r.Exit < 0 {
		return didNotRun(id, name, "check-skill-drift.sh", r)
	}
	if bad := statusRows(r.Out, "FAIL"); len(bad) > 0 {
		return Row{ID: id, Check: name, Status: Fail, Detail: clean(strings.Join(bad, "; ")), Fix: fix}
	}
	n := len(statusRows(r.Out, "PASS"))
	if n == 0 {
		return Row{ID: id, Check: name, Status: Warn, Fix: fix,
			Detail: "no installed skill to compare (every harness directory is absent)"}
	}
	return Row{ID: id, Check: name, Status: Pass, Detail: fmt.Sprintf("%d installed copies match the tracked launcher", n)}
}
