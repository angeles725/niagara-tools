package n4kit

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// fakeScript prints which tool ran and its arguments, and exits with --exit=<n> when that is the first argument.
const fakeScript = "#!/usr/bin/env bash\n" +
	"case \"${1:-}\" in --exit=*) code=\"${1#--exit=}\" ;; *) code=0 ;; esac\n" +
	"printf 'ran %s [%s]\\n' \"$(basename \"$0\")\" \"$*\"\n" +
	"exit \"$code\"\n"

// tools are the fake scripts a kit root holds, relative to the repository root (the parent of the kit root).
var tools = []string{
	"build-n4-module-kit/toolbelt/scaffold-module.sh",
	"build-n4-module-kit/toolbelt/build.sh",
	"scripts/ng-deploy.sh",
	"build-n4-module-kit/toolbelt/report-module.sh",
	"build-n4-module-kit/toolbelt/kit-state.sh",
}

// fakeRepo makes a repository root holding the fake tools; extra are more fake scripts to add.
// Call it before t.Parallel: a concurrent fork can inherit a script's open writer
// and make another test's exec fail with ETXTBSY. The tools can run in parallel.
func fakeRepo(t *testing.T, extra ...string) (repo, kit string) {
	t.Helper()
	repo = t.TempDir()
	for _, rel := range append(append([]string{}, tools...), extra...) {
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(fakeScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return repo, filepath.Join(repo, "build-n4-module-kit")
}

// run calls Main with kit as the kit root and returns the exit code, stdout and stderr.
func run(t *testing.T, kit string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	env := map[string]string{RootEnv: kit}
	s := cli.Stdio{Out: &out, Err: &errb, Getenv: func(n string) string { return env[n] }}
	code := Main(args, s)
	return code, out.String(), errb.String()
}
