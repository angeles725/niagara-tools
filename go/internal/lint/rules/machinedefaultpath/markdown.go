package machinedefaultpath

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// The markdown pass (#1504): a *.md file under the root is read for a machine path that names a real account, in
// prose and in a fenced command alike, because a reader copies the command. It is not a default value, so the rows say
// "path" and not "default". A path counts when it starts a word (a URL such as https://host/home/x does not), is a
// home (/home/<name>/), a macOS or WSL user directory (/Users/<name>/, /mnt/<drive>/Users/<name>/) or a Windows one
// (<drive>:\Users\<name>\), and <name> starts with a letter or digit: <user>, $USER, %USERNAME% and ~ are the
// placeholders the guides use. A few neutral names (user, you, example, Public...) and the JACE platform account
// /home/niagara/ are not accounts. Only the first path of a line is a row.
var (
	accountPath = regexp.MustCompile(`(?i)(?:^|[^\w./:-])((?:/mnt/[a-z]|[a-z]:)?[\\/]+(?:home|users)[\\/]+([a-z0-9][a-z0-9._-]*)[^\s\x60"'<>)\]]*)`)
	neutral     = map[string]bool{"user": true, "username": true, "account": true, "name": true, "you": true, "me": true,
		"yourname": true, "example": true, "public": true, "default": true, "niagara": true}
)

// markdown is the machine paths of a markdown file, the first per line.
func markdown(f *javasrc.File) []lint.Finding {
	var r perLine
	for i, line := range f.Raw {
		for _, m := range accountPath.FindAllStringSubmatch(line, -1) {
			if !neutral[strings.ToLower(m[2])] {
				r.push(i, lint.Finding{Line: i + 1, Msg: `machine-specific path "` + m[1] + `" in a markdown line` +
					" -- name the account with a placeholder such as <user>; a real home directory is the developer's machine, not the module's"})
				break
			}
		}
	}
	return r.out
}
