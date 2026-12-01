package plan

// Secrets is the operator's policy for the tools that take a secret the caller never passes as an
// argument (n4_create_user's password), fixed at server start.
type Secrets struct {
	// EnvPrefixes are the prefixes (--password-env-prefix) an environment variable must start with
	// to be named as a password source.
	EnvPrefixes []string
	// Dir is --secret-dir: the directory whose files a tool may name as a password source ("" none).
	Dir string
	// CredentialEnv is the session credential prefix (--credential-env): <it>_USER and
	// <it>_PASSWORD are never a source, and nothing may hold the session's own password.
	CredentialEnv string
	// Getenv reads an environment variable of the server process.
	Getenv func(name string) string
	// RefuseInsecureTLS is whether the station at baseURL is one the server does not verify the
	// certificate of (--insecure-tls) and the operator did not allow a password to go to
	// (--allow-insecure-tls-passwords). Nil: none is refused.
	RefuseInsecureTLS func(baseURL string) bool
	// Login makes one HTTP Basic login of user at the station baseURL over the TLS settings of its
	// session, never retried, and returns nil when the station accepted it.
	Login func(baseURL, user string, password []byte) error
}

// Configured is whether the operator named any password source.
func (s Secrets) Configured() bool { return len(s.EnvPrefixes) > 0 || s.Dir != "" }
