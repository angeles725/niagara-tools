package buildmodule

import "github.com/angeles725/niagara-tools/go/internal/winpath"

// msgWinRead says a Windows drive path was read as its WSL mount (once per path).
const msgWinRead = "build.sh: INFO — %s read as %s"

// readWindowsPaths reads <module-root> and niagara_home given as a Windows drive path (C:\Niagara\... or
// C:/Niagara/...) as /mnt/c/..., so the operator does not translate the one form a Windows install always has by
// hand (#1498). Every other value, a UNC path included, stays as given for the checks that follow to judge.
func (b *build) readWindowsPaths() {
	for _, p := range []*string{&b.opt.root, &b.opt.home} {
		if out, changed, err := winpath.ToWSL(*p); err == nil && changed {
			b.say(msgWinRead, *p, out)
			*p = out
		}
	}
}
