package cli

import (
	"os"
	"strings"
	"testing"
)

func TestPasswordSourceFlagsParseRepeatAndKeepTheirOrder(t *testing.T) {
	cfg, _, err := Parse([]string{"--password-env-prefix", "LABPW", "--secret-dir", "/s", "--password-env-prefix=OTHER"})
	if err != nil || strings.Join(cfg.PasswordEnvPrefixes, ",") != "LABPW,OTHER" || cfg.SecretDir != "/s" {
		t.Errorf("cfg = %+v, err %v", cfg, err)
	}
}

func TestPasswordSourceFlagsAreCheckedAtStart(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	loose := t.TempDir()
	if err := os.Chmod(loose, 0o777); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want string // "" accepted
	}{
		{[]string{"--password-env-prefix", "LAB_PW1", "--secret-dir", dir}, ""},
		{[]string{"--password-env-prefix", ""}, "--password-env-prefix must start an environment variable name"},
		{[]string{"--password-env-prefix", "LAB PW"}, "--password-env-prefix must start an environment variable name"},
		{[]string{"--password-env-prefix", "1LAB"}, "--password-env-prefix must start an environment variable name"},
		{[]string{"--secret-dir", dir + "/missing"}, "--secret-dir " + dir + "/missing cannot be inspected"},
		{[]string{"--secret-dir", loose}, "--secret-dir " + loose + " is group/world-writable"},
	} {
		cfg, _, uerr := Parse(c.args)
		if uerr != nil {
			t.Fatalf("%q: %v", c.args, uerr)
		}
		err := Check(cfg)
		switch {
		case c.want == "" && err != nil, c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%q: %v, want %q", c.args, err, c.want)
		}
	}
}

func TestThePasswordPolicyOfTheWriteStateNamesTheOperatorsSources(t *testing.T) {
	state := t.TempDir()
	if err := os.Chmod(state, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, _, _ := Parse([]string{"--allow-writes", "--credential-env", "LAB", "--password-env-prefix", "LABPW",
		"--secret-dir", "/s", "--state-dir", state})
	ws, err := NewWriteState(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := ws.Secrets
	if !p.Configured() || p.CredentialEnv != "LAB" || p.Dir != "/s" || len(p.EnvPrefixes) != 1 || p.Getenv == nil || p.Login == nil {
		t.Errorf("policy = %+v", p)
	}
	none, _, _ := Parse(nil)
	if (passwordPolicy(none)).Configured() {
		t.Error("a policy without sources is configured")
	}
}
