package kitstate

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

const (
	previewHelp = "usage: kit-state.sh set-field [--apply] <module-root> niagara_target|plugin_version|api_inventory <value>\n" +
		"Dry run by default. --apply silently updates one field in the module's BUILD-STATE.md.\n" +
		"Use 2 to 4 dotted numbers for versions, or unknown for any field.\n" +
		"For api_inventory, quote the summary after 'api_inventory:' from api-inventory.sh --state-line.\n"
	badState    = "kit-state: set-field requires one valid, non-generated module envelope in BUILD-STATE.md\n"
	noState     = "kit-state: set-field cannot read a regular module BUILD-STATE.md\n"
	moduleState = "<!-- build-state.v1 -->\nmodule: Demo\nretro_required: true\nretro_pending: false\n" +
		"expected_signer: unrelated\nniagara_target: 4.14 # private note\n<!-- /build-state.v1 -->\n"
)

func checkPreview(t *testing.T, root, state string, want int, stdout, stderr string, args ...string) {
	t.Helper()
	path := filepath.Join(root, "BUILD-STATE.md")
	testutil.WriteFile(t, path, state)
	code, out, errs := run(root, args...)
	if code != want || out != stdout || errs != stderr {
		t.Errorf("got (%d, %q, %q), want (%d, %q, %q)", code, out, errs, want, stdout, stderr)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != state {
		t.Errorf("input changed: %v", err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
		t.Errorf("unexpected directory contents: %v, %v", entries, err)
	}
}

func TestSetFieldPreview(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, text, key, value, out string }{
		{"replace", moduleState, "niagara_target", "4.15.6.20", "dry run: niagara_target: 4.14 -> 4.15.6.20\n"},
		{"add", moduleState, "plugin_version", "7.6.22", "dry run: plugin_version: (absent) -> 7.6.22\n"},
		{"unset", moduleState, "niagara_target", "unknown", "dry run: niagara_target: 4.14 -> unknown\n"},
		{"unchanged", moduleState, "niagara_target", "4.14", "dry run: niagara_target: 4.14 -> 4.14\n"},
		{"windows", "\ufeff" + strings.ReplaceAll(strings.Replace(moduleState, "niagara_target: 4.14", "plugin_version: unknown", 1), "\n", "\r\n"),
			"plugin_version", "7.6", "dry run: plugin_version: unknown -> 7.6\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			checkPreview(t, root, tt.text, 0, tt.out, "", "set-field", root, tt.key, tt.value)
		})
	}
}

func TestSetFieldRejectsBadState(t *testing.T) {
	t.Parallel()
	change := func(from, to string) string { return strings.Replace(moduleState, from, to, 1) }
	for name, text := range map[string]string{
		"generated":         "\ufeff" + gen.GeneratedLine + "\n" + moduleState,
		"kit":               change("Demo", "kit"),
		"no envelope":       "private note",
		"unclosed":          change("<!-- /build-state.v1 -->", ""),
		"stray marker":      moduleState + "<!-- build-state.v1 --> trailing\n",
		"nested":            change("module:", "<!-- build-state.v1 -->\nmodule:") + "<!-- /build-state.v1 -->\n",
		"multiple":          moduleState + change("Demo", "Other"),
		"duplicate module":  change("Demo", "Demo\nmodule: Other"),
		"duplicate boolean": change("true", "false\nretro_required: true"),
		"missing boolean":   change("retro_pending: false", ""),
		"duplicate target":  change("4.14", "4.14\nniagara_target: 4.15"),
		"bad old value":     change("4.14", "private"),
		"bad sibling":       change("4.14", "4.14\nplugin_version: private"),
		"bad signer":        change("unrelated", "private note"),
		"indented":          change("niagara_target", " niagara_target"),
		"missing colon":     change("niagara_target:", "niagara_target"),
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			checkPreview(t, root, text, 1, "", badState, "set-field", root, "niagara_target", "4.15")
		})
	}
}

func TestSetFieldUsage(t *testing.T) {
	t.Chdir(t.TempDir()) // Even a misparsed --write set-field must stay in scratch.
	root := t.TempDir()
	checkPreview(t, root, moduleState, 0, previewHelp, "", "set-field", "--help")
	for _, args := range [][]string{
		{"set-field"}, {"set-field", "", "niagara_target", "4.15"},
		{"set-field", root, "api_inventory", "4.15"}, {"set-field", root, "expected_signer", "4.15"},
		{"set-field", root, "niagara_target", "4"}, {"set-field", root, "plugin_version", "7.6.22.1.2"},
		{"set-field", root, "plugin_version", "7.6\nmodule: Other"},
		{"set-field", root, "niagara_target", "4.15", "--apply"},
		{"set-field", "--write", "niagara_target", "4.15"}, {"--write", "set-field"},
		{"--write", "set-field", root, "niagara_target", "4.15"},
	} {
		checkPreview(t, root, moduleState, 2, "", previewHelp, args...)
	}
}

// The generated views and --write still treat --help as a usage error.
func TestGeneratedStateUsageUnchanged(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"build-state", "retro-index", "lint-index", "--write"} {
		t.Run(name, func(t *testing.T) {
			if code, out, errs := run("", name, "--help"); code != 2 || out != "" || errs != usage {
				t.Errorf("got (%d, %q, %q), want usage", code, out, errs)
			}
		})
	}
}

func TestSetFieldResolvesLinkBeforeParent(t *testing.T) {
	root, actual := t.TempDir(), t.TempDir()
	testutil.WriteIn(t, root, "BUILD-STATE.md", strings.Replace(moduleState, "4.14", "4.12", 1))
	testutil.WriteIn(t, actual, "BUILD-STATE.md", moduleState)
	child := filepath.Join(actual, "child")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run("", "set-field", link+"/..", "niagara_target", "4.15")
	if code != 0 || out != "dry run: niagara_target: 4.14 -> 4.15\n" || errs != "" {
		t.Fatalf("got (%d, %q, %q)", code, out, errs)
	}
}

type failedOutput struct{}

func (failedOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestSetFieldOutputFailure(t *testing.T) {
	root := t.TempDir()
	testutil.WriteIn(t, root, "BUILD-STATE.md", moduleState)
	for _, args := range [][]string{{"set-field", "--help"}, {"set-field", root, "niagara_target", "4.15"}} {
		var errs strings.Builder
		code := Main(args, cli.Stdio{Out: failedOutput{}, Err: &errs})
		if code != 3 || errs.String() != "kit-state: set-field cannot write output\n" {
			t.Errorf("%q: got (%d, %q)", args, code, errs.String())
		}
	}
	if b, err := os.ReadFile(filepath.Join(root, "BUILD-STATE.md")); err != nil || string(b) != moduleState {
		t.Fatalf("input changed: %v", err)
	}
}

func TestSetFieldLocation(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	check := func(want int, msg string) {
		t.Helper()
		if code, out, errs := run(kit(t), "set-field", root, "niagara_target", "4.15"); code != want || out != "" || errs != msg {
			t.Errorf("got (%d, %q, %q), want (%d, empty, %q)", code, out, errs, want, msg)
		}
	}
	check(3, noState)
	path := filepath.Join(root, "BUILD-STATE.md")
	testutil.WriteFile(t, path, moduleState)
	testutil.WriteIn(t, root, "BUILD-STATE.src.md", "private")
	check(1, badState)
	if b, err := os.ReadFile(path); err != nil || string(b) != moduleState {
		t.Errorf("input changed: %v", err)
	}
}
