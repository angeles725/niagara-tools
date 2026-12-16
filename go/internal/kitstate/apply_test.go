package kitstate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

const summary = "imports=1 packages=1 tridium=0 deprecated=not checked reflection=0"

func TestApplyField(t *testing.T) {
	t.Parallel()
	with := func(line string) string {
		return strings.Replace(moduleState, "<!-- /build-state", line+"\n<!-- /build-state", 1)
	}
	windows := func(text string) string {
		return "\ufeff" + strings.ReplaceAll(strings.TrimSuffix(text, "\n"), "\n", "\r\n")
	}
	const outside = "niagara_target: 4.14\n"
	for _, tc := range []struct{ name, field, value, before, after string }{
		{"replace", "niagara_target", "4.15", outside + moduleState, outside + strings.Replace(moduleState, "4.14", "4.15", 1)},
		{"add", "plugin_version", "7.6", windows(moduleState), windows(with("plugin_version: 7.6"))},
		{"unset", "niagara_target", "unknown", windows(moduleState), windows(strings.Replace(moduleState, "4.14", "unknown", 1))},
		{"inventory", "api_inventory", summary, with("api_inventory:\tunknown  # note"), with("api_inventory:\t" + summary + "  # note")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "BUILD-STATE.md")
			if err := os.WriteFile(path, []byte(tc.before), 0o600); err != nil {
				t.Fatal(err)
			}
			for i := range 2 {
				before, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				code, out, errs := run(root, "set-field", "--apply", root, tc.field, tc.value)
				if code != 0 || out != "" || errs != "" {
					t.Fatalf("got (%d, %q, %q)", code, out, errs)
				}
				if b, err := os.ReadFile(path); err != nil || string(b) != tc.after {
					t.Fatalf("wrong bytes %q: %v", b, err)
				}
				after, err := os.Stat(path)
				if err != nil || after.Mode().Perm() != 0o600 || os.SameFile(before, after) != (i == 1) {
					t.Fatalf("expected atomic replacement then no-op, mode 0600: %v", err)
				}
				if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
					t.Fatalf("unexpected files %v: %v", entries, err)
				}
			}
		})
	}
}

func TestApplyRefusesUnsafeState(t *testing.T) {
	t.Parallel()
	for _, state := range []string{moduleState + moduleState, "<!-- GENERATED -->\n" + moduleState,
		strings.Replace(moduleState, "module: Demo", "module: Demo\napi_inventory: handwritten", 1)} {
		root := t.TempDir()
		checkPreview(t, root, state, 1, "", badState, "set-field", "--apply", root, "api_inventory", summary)
	}
	root := t.TempDir()
	checkPreview(t, root, moduleState, 2, "", previewHelp, "set-field", "--apply", root, "live_verify", "ok")
	checkPreview(t, root, moduleState, 2, "", previewHelp, "set-field", "--apply", root, "plugin_version", "7.6\nmodule: Other")
}

func TestApplySameReadOnlyValue(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "BUILD-STATE.md")
	if err := os.WriteFile(path, []byte(moduleState), 0o444); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(root, "set-field", "--apply", root, "niagara_target", "4.14")
	if code != 0 || out != "" || errs != "" {
		t.Fatalf("got (%d, %q, %q)", code, out, errs)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != moduleState {
		t.Fatalf("ledger changed: %v", err)
	}
}

func TestApplyRefusesBusyLedger(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testutil.WriteIn(t, root, "BUILD-STATE.md", moduleState)
	testutil.WriteIn(t, root, "BUILD-STATE.md.lock", "held")
	for _, value := range []string{"4.14", "4.15"} {
		code, out, errs := run(root, "set-field", "--apply", root, "niagara_target", value)
		if code != 3 || out != "" || errs != "kit-state: BUILD-STATE.md.lock exists; check for an active writer\n" {
			t.Errorf("%s: got (%d, %q, %q)", value, code, out, errs)
		}
	}
	for file, want := range map[string]string{"BUILD-STATE.md": moduleState, "BUILD-STATE.md.lock": "held"} {
		if b, err := os.ReadFile(filepath.Join(root, file)); err != nil || string(b) != want {
			t.Errorf("changed %s: %v", file, err)
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 2 {
		t.Fatalf("unexpected files %v: %v", entries, err)
	}
}
