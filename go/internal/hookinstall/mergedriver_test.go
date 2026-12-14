package hookinstall

import "testing"

const driverCommand = "scripts/registry-merge.sh %O %A %B %P"

// TestHooksSetTheRegistryMergeDriver: install writes the driver .gitattributes names; a second run
// leaves one value; a driver the user set differently is replaced (the name is the kit's).
func TestHooksSetTheRegistryMergeDriver(t *testing.T) {
	f := newFixture(t)
	for _, run := range []string{"first", "second"} {
		if code, out, errText := f.hooks(f.repo); code != 0 {
			t.Fatalf("%s: exit %d, %q, %q", run, code, out, errText)
		}
		if got := f.local("merge.registry-json.driver"); got != driverCommand {
			t.Errorf("%s run: driver = %q", run, got)
		}
		if got := f.local("merge.registry-json.name"); got == "" {
			t.Errorf("%s run: no merge.registry-json.name", run)
		}
	}
	git(t, f.repo, "config", "--local", "merge.registry-json.driver", "true")
	f.hooks(f.repo)
	if got := f.local("merge.registry-json.driver"); got != driverCommand {
		t.Errorf("a different driver was left: %q", got)
	}
}

// TestHooksUninstallUnsetsOnlyTheKitsMergeDriver: --uninstall removes the driver it set, and leaves a
// driver the user pointed elsewhere.
func TestHooksUninstallUnsetsOnlyTheKitsMergeDriver(t *testing.T) {
	f := newFixture(t)
	f.hooks(f.repo)
	if code, out, errText := f.hooks(f.repo, "--uninstall"); code != 0 {
		t.Fatalf("uninstall: exit %d, %q, %q", code, out, errText)
	}
	for _, key := range []string{"merge.registry-json.driver", "merge.registry-json.name"} {
		if got := f.local(key); got != "" {
			t.Errorf("%s still %q after --uninstall", key, got)
		}
	}
	f.hooks(f.repo)
	git(t, f.repo, "config", "--local", "merge.registry-json.driver", "my-own-driver %A")
	f.hooks(f.repo, "--uninstall")
	if got := f.local("merge.registry-json.driver"); got != "my-own-driver %A" {
		t.Errorf("a user's own driver was changed to %q", got)
	}
}
