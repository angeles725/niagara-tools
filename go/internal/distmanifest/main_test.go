package distmanifest

import (
	"bytes"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func run(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: func(string) string { return "" }})
	return code, o.String(), e.String()
}

func synthDist(t *testing.T, extra ...entry) string {
	t.Helper()
	return writeDist(t, append(extra, entry{ManifestPath, synthManifest})...)
}

func TestMainReport(t *testing.T) {
	p := synthDist(t, entry{"s/a.hdb", "x"}, entry{"s/b.HDB", "x"}, entry{"s/h/", ""}, entry{"security/.kr", "x"}, entry{"security/keystore/k", "x"})
	code, out, errOut := run(t, p)
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	for _, want := range []string{
		"installable: backupdist (vendor Tridium, version 0)", "host id: Syn-1", "licence mode: Perpetual",
		"target OS: syn-os 10.0 (exact)", "module  alpha", "platform accounts: 2", "directories marked clean: ~stations",
		"*.hdb: 2", "*.adb: 0", ".kr: 1", "keystore: 1", "passphrase validator: present", "without the passphrase",
		"dependencies not compared", "code-derived", "not yet checked against a real backup",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	for _, secret := range []string{"SYNTHETIC", "u1", "u2"} {
		if strings.Contains(out, secret) {
			t.Errorf("report shows %q:\n%s", secret, out)
		}
	}
}

func TestMainFacts(t *testing.T) {
	p := synthDist(t)
	facts := writeFile(t, "f.json", `{"modules":[{"name":"alpha","version":"4.14.0.162"}]}`)
	code, out, _ := run(t, p, "--facts", facts)
	if code != 1 || !strings.Contains(out, "unmet dependencies (1)") || !strings.Contains(out, "beta") {
		t.Errorf("code %d, out:\n%s", code, out)
	}
}

func TestMainPrintableOnly(t *testing.T) {
	x := strings.Replace(synthManifest, `name="alpha"`, "name=\"al\x1b[31mpha\"", 1)
	_, out, _ := run(t, writeDist(t, entry{ManifestPath, x}))
	if strings.Contains(out, "\x1b") {
		t.Errorf("an escape byte from the file reached the terminal: %q", out)
	}
}

func TestMainUsageErrors(t *testing.T) {
	good := synthDist(t)
	for _, args := range [][]string{
		{}, {good, "extra"}, {good, "--facts"}, {good, "--bogus"}, {"--facts", good}, {t.TempDir() + "/absent.dist"},
		{good, "--facts", t.TempDir() + "/absent.json"},
		{writeDist(t, entry{"a", "x"})}, {writeDist(t, entry{"../x", "x"}, entry{ManifestPath, synthManifest})},
	} {
		if code, _, errOut := run(t, args...); code != 3 || !strings.Contains(errOut, "dist-manifest-report:") {
			t.Errorf("args %v: code %d, stderr %q", args, code, errOut)
		}
	}
}

func TestMainHelp(t *testing.T) {
	code, out, _ := run(t, "--help")
	if code != 0 || !strings.Contains(out, "untrusted input") || !strings.Contains(out, "code-derived") {
		t.Errorf("code %d, out:\n%s", code, out)
	}
}

func TestCountEntries(t *testing.T) {
	c := CountEntries([]string{"a.hdb", "d/b.ADB", "d/", "x/.kr", "k.kr", "keystore/", "keystore/f", "z/keystore", "keystoreX/f", ".kr/"})
	if c != (Counts{Total: 10, HDB: 1, ADB: 1, KR: 1, Keystore: 2}) {
		t.Errorf("counts = %+v", c)
	}
}
