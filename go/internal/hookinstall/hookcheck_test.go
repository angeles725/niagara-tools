package hookinstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	driverFix = "fix: scripts/install-hooks.sh --ensure"
	driverVal = "scripts/registry-merge.sh %O %A %B %P"
)

// installed is a fixture whose clone ran the installer: core.hooksPath and the merge driver are the kit's.
func installed(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	if code, out, errText := f.hooks(f.repo); code != 0 {
		t.Fatalf("install: exit %d, %q, %q", code, out, errText)
	}
	return f
}

// TestCheckMatchingConfigIsSilent: after an install --check exits 0 and prints nothing.
func TestCheckMatchingConfigIsSilent(t *testing.T) {
	f := installed(t)
	code, out, errText := f.hooks(f.repo, "--check")
	expect(t, "check", code, out, errText, 0, "", "")
}

// TestCheckNamesEachMissingDriverKeyAndWritesNothing: one line per missing item, naming the key and the fix;
// the config is left as it was.
func TestCheckNamesEachMissingDriverKeyAndWritesNothing(t *testing.T) {
	f := installed(t)
	git(t, f.repo, "config", "--local", "--unset", "merge.registry-json.driver")
	git(t, f.repo, "config", "--local", "--unset", "merge.registry-json.name")
	code, out, errText := f.hooks(f.repo, "--check")
	expect(t, "check", code, out, errText, 1,
		"install-hooks: merge.registry-json.driver is unset (expected \""+driverVal+"\") — "+driverFix+"\n"+
			"install-hooks: merge.registry-json.name is unset (expected \"mcp-n4 registry merge by tool name\") — "+driverFix+"\n", "")
	if got := f.local("merge.registry-json.driver"); got != "" {
		t.Errorf("--check wrote the driver: %q", got)
	}
}

// TestCheckNamesADriverThatDiffers: a driver pointed elsewhere is named with its value.
func TestCheckNamesADriverThatDiffers(t *testing.T) {
	f := installed(t)
	git(t, f.repo, "config", "--local", "merge.registry-json.driver", "true")
	code, out, errText := f.hooks(f.repo, "--check")
	expect(t, "check", code, out, errText, 1,
		"install-hooks: merge.registry-json.driver is \"true\" (expected \""+driverVal+"\") — "+driverFix+"\n", "")
	if got := f.local("merge.registry-json.driver"); got != "true" {
		t.Errorf("--check changed the driver to %q", got)
	}
}

// TestCheckUnsetHooksPath: a clone that never ran the installer fails the check and is told how to opt in.
func TestCheckUnsetHooksPath(t *testing.T) {
	f := newFixture(t)
	code, out, errText := f.hooks(f.repo, "--check")
	if code != 1 || errText != "" || !strings.Contains(out, "install-hooks: core.hooksPath is unset (expected .githooks) — fix: scripts/install-hooks.sh\n") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errText)
	}
	if !strings.Contains(out, "merge.registry-json.driver is unset") || !strings.Contains(out, "— fix: scripts/install-hooks.sh\n") {
		t.Errorf("the driver line is missing or names another fix: %q", out)
	}
	if got := f.local("core.hooksPath"); got != "" {
		t.Errorf("--check wrote core.hooksPath = %q", got)
	}
}

// TestCheckCustomHooksPathNamesForce: a custom hooksPath differs, is never changed, and the fix says --force.
func TestCheckCustomHooksPathNamesForce(t *testing.T) {
	f := newFixture(t)
	git(t, f.repo, "config", "--local", "core.hooksPath", ".custom")
	code, out, errText := f.hooks(f.repo, "--check")
	if code != 1 || errText != "" ||
		!strings.Contains(out, "install-hooks: core.hooksPath is \".custom\" (expected .githooks) — fix: scripts/install-hooks.sh --force\n") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errText)
	}
	if got := f.local("core.hooksPath"); got != ".custom" {
		t.Errorf("--check changed core.hooksPath to %q", got)
	}
}

// TestEnsureWritesOnlyWhatIsMissing: hooks active, driver gone: ensure restores the driver, says so, and
// does not run .githooks/post-merge (the hook calls ensure; running it back would recurse).
func TestEnsureWritesOnlyWhatIsMissing(t *testing.T) {
	f := installed(t)
	marker := filepath.Join(f.base, "post-merge-ran")
	write(t, filepath.Join(f.repo, ".githooks", "post-merge"), "#!/usr/bin/env bash\n: > '"+marker+"'\n", 0o755)
	git(t, f.repo, "config", "--local", "--unset", "merge.registry-json.driver")
	git(t, f.repo, "config", "--local", "merge.registry-json.name", "my own label")
	code, out, errText := f.hooks(f.repo, "--ensure")
	expect(t, "ensure", code, out, errText, 0,
		"install-hooks: ensure: set merge.registry-json.driver\ninstall-hooks: ensure: set merge.registry-json.name\n", "")
	if got := f.local("merge.registry-json.driver"); got != driverVal {
		t.Errorf("driver = %q", got)
	}
	absent(t, marker)
	code, out, errText = f.hooks(f.repo, "--ensure")
	expect(t, "second ensure", code, out, errText, 0, "", "")
}

// TestEnsureIsSilentWhenEverythingMatches: nothing to do prints nothing and changes nothing.
func TestEnsureIsSilentWhenEverythingMatches(t *testing.T) {
	f := installed(t)
	code, out, errText := f.hooks(f.repo, "--ensure")
	expect(t, "ensure", code, out, errText, 0, "", "")
}

// TestEnsureNeverOptsAClone: hooksPath unset or custom — ensure writes nothing and exits 0.
func TestEnsureNeverOptsAClone(t *testing.T) {
	for _, custom := range []string{"", ".custom"} {
		f := newFixture(t)
		if custom != "" {
			git(t, f.repo, "config", "--local", "core.hooksPath", custom)
		}
		code, out, errText := f.hooks(f.repo, "--ensure")
		expect(t, "ensure "+custom, code, out, errText, 0, "", "")
		if got := f.local("core.hooksPath"); got != custom {
			t.Errorf("core.hooksPath = %q, want %q", got, custom)
		}
		if got := f.local("merge.registry-json.driver"); got != "" {
			t.Errorf("custom %q: ensure wrote the driver %q", custom, got)
		}
	}
}

// TestCheckAndEnsureUsage: the two modes exclude each other and every other option; outside a repository exit 2.
func TestCheckAndEnsureUsage(t *testing.T) {
	f := newFixture(t)
	for _, args := range [][]string{{"--check", "--ensure"}, {"--check", "--force"}, {"--ensure", "--uninstall"}} {
		code, out, errText := f.hooks(f.repo, args...)
		expect(t, strings.Join(args, " "), code, out, errText, 2, "",
			"install-hooks: "+args[0]+" takes no other option ("+args[1]+")\n")
	}
	outside := t.TempDir()
	code, out, errText := f.hooks(outside, "--check")
	expect(t, "outside", code, out, errText, 2, "", "install-hooks: not a git repository\n")
}

// TestInstallRunsPostMergeWithoutEnsure: the installer's own post-merge run is told not to call --ensure back.
func TestInstallRunsPostMergeWithoutEnsure(t *testing.T) {
	f := newFixture(t)
	seen := filepath.Join(f.base, "seen")
	write(t, filepath.Join(f.repo, ".githooks", "post-merge"), "#!/usr/bin/env bash\nprintf '%s' \"$INSTALL_HOOKS_ENSURE\" > '"+seen+"'\n", 0o755)
	if code, out, errText := f.hooks(f.repo); code != 0 {
		t.Fatalf("exit %d, %q, %q", code, out, errText)
	}
	if got, _ := os.ReadFile(seen); string(got) != "0" {
		t.Errorf("post-merge saw INSTALL_HOOKS_ENSURE=%q, want 0", got)
	}
}
