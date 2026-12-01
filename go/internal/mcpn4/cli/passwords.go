package cli

import (
	"os"
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
)

// envPrefix is what a --password-env-prefix may be: the start of an environment variable name.
var envPrefix = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// checkPasswordSources is the start check of --password-env-prefix and --secret-dir.
func checkPasswordSources(cfg Config) error {
	for _, p := range cfg.PasswordEnvPrefixes {
		if !envPrefix.MatchString(p) {
			return &startError{"--password-env-prefix must start an environment variable name (letters, digits " +
				"and underscore), got " + pyjson.StrRepr(p)}
		}
	}
	if cfg.SecretDir != "" {
		return safety.CheckSecretDir(safety.ExpandUser(cfg.SecretDir))
	}
	return nil
}

// passwordPolicy is the operator's password-source policy for the write state of cfg: the
// prefixes, the secret directory, the session credential variables, the process environment and
// the one-shot login of n4_create_user's login_check (made over the TLS settings of the station
// the session is on, found by its URL).
func passwordPolicy(cfg Config) plan.Secrets {
	dir := ""
	if cfg.SecretDir != "" {
		dir = safety.ExpandUser(cfg.SecretDir)
	}
	login := func(baseURL, user string, password []byte) error {
		return box.LoginOnce(box.Config{BaseURL: baseURL, Username: user, Password: string(password),
			Timeout: float64(cfg.HTTPTimeout), InsecureTLS: insecureStation(cfg, baseURL), AllowHTTP: cfg.AllowHTTP})
	}
	refuse := func(baseURL string) bool { return !cfg.AllowInsecureTLSPasswords && insecureStation(cfg, baseURL) }
	return plan.Secrets{EnvPrefixes: cfg.PasswordEnvPrefixes, Dir: dir, CredentialEnv: cfg.CredentialEnv,
		Getenv: os.Getenv, Login: login, RefuseInsecureTLS: refuse}
}

// insecureStation is whether the configured station at baseURL is on --insecure-tls (found by its
// URL, which is how a session names it).
func insecureStation(cfg Config, baseURL string) bool {
	urls, _, _ := stations(cfg)
	insecure := false
	for name, url := range urls {
		if trimSlash(url) == trimSlash(baseURL) {
			for _, n := range cfg.InsecureTLS {
				insecure = insecure || n == name
			}
		}
	}
	return insecure
}

func trimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
