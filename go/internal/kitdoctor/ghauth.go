package kitdoctor

import (
	"errors"
	"fmt"
)

// checkGh asks `gh auth status` and reads ONLY its exit code: the runner discards the output (it names the
// account and the token scopes), so nothing of it can reach a row, a log or a JSON document. gh is the kit's
// ticket and merge tooling, not the build, so a missing login is a WARN.
func checkGh(h Host) Row {
	const id, name = "gh-auth", "gh auth"
	r := h.Run([]string{"gh", "auth", "status"}, h.Timeout, false)
	switch {
	case errors.Is(r.Err, errNotFound):
		return Row{ID: id, Check: name, Status: Warn, Detail: "gh not found on PATH",
			Fix: "install the GitHub CLI (https://cli.github.com), then run gh auth login"}
	case r.Err != nil:
		return Row{ID: id, Check: name, Status: Warn, Detail: "gh auth status " + r.Err.Error(),
			Fix: "run gh auth status by hand"}
	case r.Exit != 0:
		return Row{ID: id, Check: name, Status: Warn, Fix: "gh auth login",
			Detail: fmt.Sprintf("gh is not authenticated (gh auth status exit %d)", r.Exit)}
	}
	return Row{ID: id, Check: name, Status: Pass, Detail: "gh is authenticated"}
}
