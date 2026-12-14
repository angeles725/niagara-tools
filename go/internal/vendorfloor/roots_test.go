package vendorfloor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A third-party root below rc, outside vendor/ (a LICENSE beside the library, or a vendored-root: line of
// vendor/THIRD-PARTY.md), is read by the ES floor like rc/vendor (issue #1354). These tests put a stub in the
// place of node that answers one syntax-failure record per file it is given, naming the file, so what they
// pin is which files reach the driver and under which row path; the real parse is the other tests' business.

// stubNode writes a node that reports every file argument as not parsing at the floor and returns the
// environment that runs it.
func stubNode(t *testing.T) map[string]string {
	t.Helper()
	script := "#!/bin/sh\ncat >/dev/null\nshift 2\ni=0\nfor f in \"$@\"; do\n" +
		"  printf '{\"type\":\"file\",\"index\":%d,\"syntax\":{\"line\":1,\"message\":\"saw %s\",\"module\":false}}\\n' \"$i\" \"$f\"\n" +
		"  i=$((i+1))\ndone\nprintf '{\"type\":\"done\"}\\n'\n"
	node := write(t, t.TempDir(), "node", script)
	if err := os.Chmod(node, 0o755); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"KIT_NODE": node, "KIT_ACORN": "stub"}
}

func saw(rc, rel string) string {
	return "FAIL  vendor-floor  " + rel + ":1  " + notAtFloor + "saw " + rc + "//" + rel + "\n"
}

func TestThirdPartyRootIsReadWithNoVendorDir(t *testing.T) {
	t.Parallel()
	rc := t.TempDir()
	write(t, rc, "app/lib/three/LICENSE", "MIT")
	write(t, rc, "app/lib/three/addons/o.js", "x ??= 1;\n")
	write(t, rc, "app/main.js", "own code\n") // the module's own code is not the floor's business here
	code, out, errs := call(stubNode(t), rc)
	check(t, "root only", code, out, errs, ExitFail, strings.Replace(saw(rc, "app/lib/three/addons/o.js"), "//", "/", 1), "")
}

func TestRootAndVendorAreListedTogetherInPathOrder(t *testing.T) {
	t.Parallel()
	rc := rc(t, map[string]string{"z.js": "a\n", "a/lib.cjs": "b\n"})
	write(t, rc, "app/lib/three/NOTICE", "x")
	write(t, rc, "app/lib/three/o.mjs", "c\n")
	write(t, rc, "app/lib/three/LICENSE.js", "not a library, but a .js name") // listed: the walk keeps every *.js
	code, out, errs := call(stubNode(t), rc)
	want := ""
	for _, rel := range []string{"app/lib/three/LICENSE.js", "app/lib/three/o.mjs", "vendor/a/lib.cjs", "vendor/z.js"} {
		want += strings.Replace(saw(rc, rel), "//", "/", 1)
	}
	check(t, "root and vendor", code, out, errs, ExitFail, want, "")
}

func TestRootDeclaredInThirdPartyMdIsRead(t *testing.T) {
	t.Parallel()
	rc := t.TempDir()
	write(t, rc, "vendor/THIRD-PARTY.md", "vendored-root: lib/own-copy\n")
	write(t, rc, "lib/own-copy/x.js", "y\n")
	code, out, errs := call(stubNode(t), rc)
	check(t, "declared", code, out, errs, ExitFail, strings.Replace(saw(rc, "lib/own-copy/x.js"), "//", "/", 1), "")
}

func TestNoVendorAndNoRootIsStillNothingToCheck(t *testing.T) {
	t.Parallel()
	rc := t.TempDir()
	write(t, rc, "app/main.js", "own\n")
	code, out, errs := call(map[string]string{"KIT_NODE": "/nonexistent/node"}, rc)
	check(t, "own code only", code, out, errs, ExitOK, "", "lint-vendor-floor: no vendor/ under "+rc+" — nothing to check\n")
}

func TestRootWithNoJSIsNothingToCheck(t *testing.T) {
	t.Parallel()
	rc := t.TempDir()
	write(t, rc, "lib/x/LICENSE", "MIT")
	write(t, rc, "lib/x/style.css", "a{}")
	code, out, errs := call(map[string]string{"KIT_NODE": "/nonexistent/node"}, rc)
	check(t, "root with css", code, out, errs, ExitOK, "", "lint-vendor-floor: no *.js under "+rc+"/vendor or its third-party roots — nothing to check\n")
}

// A root that cannot be listed whole fails closed like vendor/ does, before any tool is asked.
func TestUnreadableRootDirIsAnEnvFault(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod 000 does not block reads")
	}
	rc := t.TempDir()
	write(t, rc, "lib/x/LICENSE", "MIT")
	write(t, rc, "lib/x/sub/a.js", "a\n")
	if err := os.Chmod(filepath.Join(rc, "lib/x/sub"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(rc, "lib/x/sub"), 0o755) })
	code, out, errs := call(stubNode(t), rc)
	locked := rc + "/lib/x/sub"
	check(t, "unreadable root", code, out, errs, ExitEnv, "",
		"lint-vendor-floor: env fault: cannot list every file under "+rc+"/lib/x: find: '"+locked+"': Permission denied\n")
}
