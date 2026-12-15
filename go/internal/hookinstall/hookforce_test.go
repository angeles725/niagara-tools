package hookinstall

import (
	"os"
	"strings"
	"testing"
)

// keptNote and recordedNote are the stdout lines --force adds, before the "active" lines.
func (f *fixture) keptNote(backup string) string {
	return "install-client-hooks: the previous " + f.hook() + " was kept as " + backup + "\n"
}

func recordedNote(tool, previous string) string {
	return tool + ": the previous core.hooksPath \"" + previous + "\" is recorded as " + previousKey +
		" in this repository's config\n"
}

// --force over a hook that differs writes the old one beside it first, never over an earlier backup.
func TestClientForceKeepsTheOverwrittenHook(t *testing.T) {
	f := newFixture(t)
	write(t, f.hook(), "#!/bin/sh\necho mine\n", 0o755)
	code, out, errText := f.client("--force", f.repo)
	expect(t, "first", code, out, errText, 0, f.keptNote(f.hook()+".bak")+f.installedLines(), "")
	if data, _ := os.ReadFile(f.hook() + ".bak"); string(data) != "#!/bin/sh\necho mine\n" {
		t.Errorf("the backup holds %q", data)
	}
	write(t, f.hook(), "#!/bin/sh\necho mine again\n", 0o755)
	code, out, errText = f.client("--force", f.repo)
	expect(t, "second", code, out, errText, 0, f.keptNote(f.hook()+".bak.2")+f.installedLines(), "")
	if data, _ := os.ReadFile(f.hook() + ".bak"); string(data) != "#!/bin/sh\necho mine\n" {
		t.Errorf("the first backup was written over: %q", data)
	}
	if data, _ := os.ReadFile(f.hook() + ".bak.2"); string(data) != "#!/bin/sh\necho mine again\n" {
		t.Errorf("the second backup holds %q", data)
	}
}

// A hook that is the template, or none, has nothing to keep; so a run without --force leaves nothing behind.
func TestClientForceKeepsNothingWhenThereIsNothingToKeep(t *testing.T) {
	f := newFixture(t)
	code, out, errText := f.client("--force", f.repo)
	expect(t, "no hook", code, out, errText, 0, f.installedLines(), "")
	code, out, errText = f.client("--force", f.repo)
	expect(t, "the template", code, out, errText, 0, f.installedLines(), "")
	absent(t, f.hook()+".bak")
	if f.local(previousKey) != "" {
		t.Errorf("%s = %q with no previous hooksPath", previousKey, f.local(previousKey))
	}
}

// --force over another core.hooksPath records the old value, so it is not lost; a second --force (the value
// is ours now) keeps the first record.
func TestClientForceRecordsThePreviousHooksPath(t *testing.T) {
	f := newFixture(t)
	git(t, f.repo, "config", "--local", "core.hooksPath", ".husky")
	code, out, errText := f.client(f.repo, "--force")
	expect(t, "--force", code, out, errText, 0, recordedNote("install-client-hooks", ".husky")+f.installedLines(), "")
	if got := f.local(previousKey); got != ".husky" {
		t.Errorf("%s = %q", previousKey, got)
	}
	code, out, errText = f.client(f.repo, "--force")
	expect(t, "again", code, out, errText, 0, f.installedLines(), "")
	if got := f.local(previousKey); got != ".husky" {
		t.Errorf("a second --force changed %s to %q", previousKey, got)
	}
}

// install-hooks --force records the old core.hooksPath too, and --uninstall puts it back and drops the record.
func TestHooksForceRecordsAndUninstallRestoresThePreviousHooksPath(t *testing.T) {
	f := newFixture(t)
	git(t, f.repo, "config", "--local", "core.hooksPath", ".custom")
	code, out, errText := f.hooks(f.repo, "--force")
	expect(t, "--force", code, out, errText, 0, recordedNote("install-hooks", ".custom")+activated+undoLine, "")
	if got := f.local(previousKey); got != ".custom" {
		t.Errorf("%s = %q", previousKey, got)
	}
	code, out, errText = f.hooks(f.repo, "--uninstall")
	expect(t, "uninstall", code, out, errText, 0,
		"install-hooks: deactivated — core.hooksPath set back to \".custom\" (recorded by --force).\n", "")
	if f.local("core.hooksPath") != ".custom" || f.local(previousKey) != "" {
		t.Errorf("core.hooksPath = %q, %s = %q", f.local("core.hooksPath"), previousKey, f.local(previousKey))
	}
	// no record: --uninstall unsets, as before
	code, out, errText = f.hooks(f.repo, "--force")
	if code != 0 || strings.Contains(errText, "REFUSING") {
		t.Fatalf("exit %d %s", code, errText)
	}
	git(t, f.repo, "config", "--local", "--unset", previousKey)
	code, out, errText = f.hooks(f.repo, "--uninstall")
	expect(t, "no record", code, out, errText, 0,
		"install-hooks: deactivated — core.hooksPath unset (default hooks restored).\n", "")
}

// Without --force nothing is recorded: an install over no hooksPath records no previous one.
func TestAnInstallRecordsNoPreviousHooksPathOfItsOwn(t *testing.T) {
	f := newFixture(t)
	f.hooks(f.repo)
	f.client(f.repo)
	if f.local(previousKey) != "" {
		t.Errorf("%s = %q", previousKey, f.local(previousKey))
	}
}
