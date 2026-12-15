package verifylive

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule: a station that refuses the connection is exit 4 and no receipt, since no check could run.
func TestAConnectFailureIsExit4(t *testing.T) {
	r := newRun(t)
	t.Setenv("FAKE_CONNECT_FAIL", "1")
	code, out, errs := r.verify()
	if code != ExitConnect {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	has(t, "stderr", errs, "verify-live: connect to Lab failed: the station refused the login\n")
	if r.receipt() != "" {
		t.Errorf("a receipt was written for a run that could not connect: %q", r.receipt())
	}
}

// Rule: no station, or no credentials, is exit 3 before anything starts; a password is never printed.
func TestNoStationOrNoCredentialsIsExit3(t *testing.T) {
	r := newRun(t)
	abs, _ := filepath.Abs(verifyFixtures)
	code, _, errs := r.do("--module", "MyModule", "--module-xml", abs+"/module.xml")
	if code != ExitEnv || !strings.Contains(errs, "no station: give --station NAME=URL") {
		t.Errorf("no station: exit %d, stderr %q", code, errs)
	}
	delete(r.env, "MCP_N4_PASSWORD")
	code, out, errs := r.verify()
	if code != ExitEnv || !strings.Contains(errs, "no credentials: export MCP_N4_USER and MCP_N4_PASSWORD") {
		t.Errorf("no credentials: exit %d, stderr %q", code, errs)
	}
	if strings.Contains(out+errs, "srv-secret-pass") || strings.Contains(out+errs, "srv-user") {
		t.Errorf("a credential value was printed:\n%s\n%s", out, errs)
	}
	if _, err := os.Stat(filepath.Join(r.fake, "server.log")); err == nil {
		t.Error("the bench client was started without credentials")
	}
}

// Rule: --credential-env names another prefix, and that prefix is what is looked for.
func TestCredentialEnvNamesThePrefix(t *testing.T) {
	r := newRun(t)
	code, _, errs := r.verify("--credential-env", "LAB")
	if code != ExitEnv || !strings.Contains(errs, "export LAB_USER and LAB_PASSWORD") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	r.env["LAB_USER"], r.env["LAB_PASSWORD"] = "u", "p"
	if code, out, errs := r.verify("--credential-env", "LAB"); code != ExitOK {
		t.Errorf("exit %d\n%s\n%s", code, out, errs)
	}
	has(t, "server.log", r.read(filepath.Join(r.fake, "server.log")), "--credential-env LAB")
}

// Rule: wrong arguments are exit 2 with the usage; nothing is started.
func TestUsageErrorsAreExit2(t *testing.T) {
	r := newRun(t)
	abs, _ := filepath.Abs(verifyFixtures)
	for name, args := range map[string][]string{
		"unknown flag":       {"--module", "MyModule", "--bogus"},
		"no module":          {"--station", "Lab=https://lab.invalid"},
		"flag without value": {"--module"},
		"bad module name":    {"--module", "../x", "--station", "Lab=https://lab.invalid"},
		"bad station":        {"--module", "MyModule", "--station", "Lab"},
		"http url":           {"--module", "MyModule", "--station", "Lab=http://lab.invalid"},
		"missing spec":       {"--module", "MyModule", "--station", "Lab=https://lab.invalid", "--spec", abs + "/nope.json"},
		"missing module.xml": {"--module", "MyModule", "--station", "Lab=https://lab.invalid", "--module-xml",
			abs + "/nope.xml"},
		"bad window": {"--module", "MyModule", "--station", "Lab=https://lab.invalid", "--log-window", "soon"},
	} {
		if code, out, errs := r.do(args...); code != ExitUsage || errs == "" || out != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, out, errs)
		}
	}
	if _, err := os.Stat(filepath.Join(r.fake, "server.log")); err == nil {
		t.Error("the bench client was started for a usage error")
	}
	if code, out, _ := r.do("--help"); code != ExitOK || !strings.Contains(out, "usage: verify-live.sh") {
		t.Errorf("--help: exit %d, stdout %q", code, out)
	}
}

// Rule: --insecure-tls is passed to the server only with the credential opt-in for that station, as mcp-n4 requires.
func TestInsecureTLSNeedsTheCredentialOptIn(t *testing.T) {
	r := newRun(t)
	code, _, errs := r.verify("--insecure-tls")
	if code != ExitUsage || !strings.Contains(errs, "--insecure-tls needs --allow-insecure-tls-credentials Lab") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	code, _, errs = r.verify("--insecure-tls", "--allow-insecure-tls-credentials", "Other")
	if code != ExitUsage || errs == "" {
		t.Errorf("another station's opt-in: exit %d, stderr %q", code, errs)
	}
	if code, out, errs := r.verify("--insecure-tls", "--allow-insecure-tls-credentials", "Lab"); code != ExitOK {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	has(t, "server.log", r.read(filepath.Join(r.fake, "server.log")),
		"--insecure-tls Lab --allow-insecure-tls-credentials Lab")
}

// Rule: the server is started read-only: no --allow-writes, no write scope, and the bench client no --execute.
func TestTheServerIsStartedReadOnly(t *testing.T) {
	r := newRun(t)
	if code, out, errs := r.verify(); code != ExitOK {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	log := r.read(filepath.Join(r.fake, "server.log"))
	for _, bad := range []string{"--allow-writes", "--write-scope", "--execute", "--allow-destructive"} {
		if strings.Contains(log, bad) {
			t.Errorf("server.log holds %s:\n%s", bad, log)
		}
	}
	has(t, "server.log", log, "--station Lab=https://lab.invalid")
}
