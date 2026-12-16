// Package signingaudit implements scripts/audit-signing-roots.sh. The launcher checks
// that the kit lint is installed; the audit runs that lint in process, not a second build.
package signingaudit

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/structure"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// Main validates every directory before printing anything. An empty tree or a failed
// lint stops the audit where it occurred, without a misleading final count.
func Main(args []string, s cli.Stdio) int {
	if len(args) == 0 {
		fmt.Fprintln(s.Err, "usage: audit-signing-roots.sh <client-dir>...")
		return 2
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(s.Err, "audit-signing-roots: "+format+"\n", a...)
		return 3
	}
	for _, dir := range args {
		if !lint.IsDir(dir) {
			return fail("not a directory: %s", dir)
		}
	}

	seen := make(map[string]bool)
	missing := 0
	for _, dir := range args {
		states, err := moduleStates(dir, s)
		if err != nil {
			return fail("cannot sort module paths under %s: %v", dir, err)
		}
		if len(states) == 0 {
			return fail("no module (BUILD-STATE.md) under %s", dir)
		}
		for _, state := range states {
			mod := lint.Dirname(state)
			root, err := missingRoot(mod)
			if err != nil {
				return fail("lint-structure could not run on %s:\n%s", mod, err)
			}
			// The old audit read every label, including those of duplicate and clean modules.
			signer := recordedSigner(state, s)
			// Only an L15 row supplies a shared root. Otherwise count each module.
			key := cmp.Or(root, mod)
			if seen[key] {
				continue
			}
			seen[key] = true
			if root != "" {
				missing++
				fmt.Fprintf(s.Out, "NO-SIGNING-BLOCK  %s  (expected_signer: %s)\n", root, signer)
			}
		}
	}
	plural := "roots"
	if missing == 1 {
		plural = "root"
	}
	fmt.Fprintf(s.Out, "audit-signing-roots: %d gradle %s without the niagaraSigning block, of %d audited\n", missing, plural, len(seen))
	if missing > 0 {
		return 1
	}
	return 0
}

// Unlike lint.Walk, the audit includes *-worktrees and doesn't follow a symlink
// argument. Preserve the spelling of relative paths and sort full state paths.
func moduleStates(root string, s cli.Stdio) ([]string, error) {
	st, err := os.Lstat(root)
	if err != nil || !st.IsDir() {
		return nil, nil
	}
	var paths []string
	var walk func(string)
	walk = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			// find | sort diagnosed an unreadable subtree but kept the other states.
			quoted := strerror.FindQuote(dir)
			locale := cmp.Or(s.Env("LC_ALL"), s.Env("LC_MESSAGES"), s.Env("LANG"))
			if locale != "" && locale != "C" && locale != "POSIX" {
				quoted = "‘" + dir + "’"
			}
			fmt.Fprintf(s.Err, "find: %s: %s\n", quoted, strerror.Text(err))
		}
		prefix := strings.TrimSuffix(dir, "/") + "/"
		for _, entry := range entries {
			name := entry.Name()
			switch {
			case name == "BUILD-STATE.md" && entry.Type().IsRegular():
				paths = append(paths, prefix+name)
			case entry.IsDir() && !strings.HasPrefix(name, ".") && name != "node_modules" && name != "build":
				walk(prefix + name)
			}
		}
	}
	walk(root)
	if len(paths) < 2 {
		return paths, nil
	}
	// The first module supplies the shared root's signer. Use the original system
	// sort and its inherited collation, not Go's byte order. NUL keeps paths intact.
	cmd := exec.Command("sort", "-z")
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	cmd.Stderr = s.Err
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

var (
	checkStructure = lint.Command(structure.Spec())
	l15            = regexp.MustCompile(`(?m)^(?:WARN|FAIL)  lint-structure  (.*?)  L15: `)
	signerField    = regexp.MustCompile(`(?m)^` + buildstatefields.SignerKey + `:[[:blank:]\r\v\f]*([A-Za-z0-9._-]+)`)
)

// Keep the combined output for exit 3. Other FAILs do not decide this audit.
func missingRoot(mod string) (string, error) {
	var out bytes.Buffer
	if checkStructure([]string{"lint-structure", mod}, cli.Stdio{Out: &out, Err: &out}) == 3 {
		return "", errors.New(strings.TrimRight(out.String(), "\n"))
	}
	if row := l15.FindSubmatch(out.Bytes()); row != nil {
		return string(row[1]), nil
	}
	return "", nil
}

// The display label is the first alias token at column zero, not a validated
// envelope or a resolved signing configuration. A comment or suffix is ignored.
func recordedSigner(state string, s cli.Stdio) string {
	data, err := os.ReadFile(state)
	if err != nil {
		fmt.Fprintf(s.Err, "sed: can't read %s: %s\n", state, strerror.Text(err))
	}
	if m := signerField.FindSubmatch(data); m != nil && string(m[1]) != buildstatefields.SignerUnknown {
		return string(m[1])
	}
	return "not recorded"
}
