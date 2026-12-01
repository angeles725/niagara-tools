package writeops

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"

// The results of login_check.
const (
	loginOK     = "ok"
	loginFailed = "failed"
	loginNotRun = "not_run"
)

// loginCheck is the one login of the new user, run after a verified read-back: one HTTP Basic login
// to the session's station over the TLS settings of the session, with a client of its own (so a
// failure never latches the server or the session), never retried on a 401 or 403 (five failures
// lock the account). The password is read from its source once more, and the check is not run when
// the source no longer holds what the plan was made from.
func loginCheck(w *plan.State, a userArgs, baseURL string, planned []byte) func(user string) string {
	fingerprint, pol, source := w.Tokens.Fingerprint(planned), w.Secrets, a.source
	return func(user string) string {
		if pol.Login == nil {
			return loginNotRun
		}
		password, err := readPassword(pol, source)
		if err != nil {
			return loginNotRun
		}
		defer wipe(password)
		if w.Tokens.Fingerprint(password) != fingerprint {
			return loginNotRun
		}
		if err := pol.Login(baseURL, user, password); err != nil {
			return loginFailed
		}
		return loginOK
	}
}
