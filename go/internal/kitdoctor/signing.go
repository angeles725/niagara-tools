package kitdoctor

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// profileDirs are the places of the user's home that hold signing profiles (the plugin's default directory
// and the one the kit's signing notes use), as signing-inventory searches them.
var profileDirs = []string{".tridium/security", ".config/n4-signing"}

// checkSigning looks at the signing configuration by path and stat ONLY: the profile files exist and the
// user can read them. Their content is private material: this check never opens, reads, hashes or prints
// it, and prints no file name. Validating a certificate or key is toolbelt/signing-doctor.sh, run by hand.
func checkSigning(h Host) Row {
	gids, _ := os.Getgroups()
	return checkSigningAs(h, os.Getuid(), append(gids, os.Getgid()))
}

func checkSigningAs(h Host, uid int, gids []int) Row {
	const id, name = "signing-config", "Signing configuration"
	total, bad := 0, 0
	for _, d := range profileDirs {
		files, _ := filepath.Glob(filepath.Join(h.Home, d, "*.signing.xml"))
		for _, p := range files {
			info, err := os.Stat(p)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			total++
			st, ok := info.Sys().(*syscall.Stat_t)
			if !ok || !readableBy(info.Mode(), int(st.Uid), int(st.Gid), uid, gids) {
				bad++
			}
		}
	}
	switch {
	case total == 0:
		return Row{ID: id, Check: name, Status: Warn,
			Detail: "no *.signing.xml profile file under ~/.tridium/security or ~/.config/n4-signing",
			Fix: "create a signing profile in ~/.tridium/security (build-verify.md, Signing per deploy target), " +
				"then validate it with toolbelt/signing-doctor.sh --cert <file> --key <file>"}
	case bad > 0:
		return Row{ID: id, Check: name, Status: Fail,
			Detail: fmt.Sprintf("%d of %d signing profile files not readable by this user", bad, total),
			Fix:    "chmod u+r the profile file(s) under ~/.tridium/security or ~/.config/n4-signing"}
	}
	return Row{ID: id, Check: name, Status: Pass,
		Detail: fmt.Sprintf("%d signing profile files present and readable (stat only; content never read)", total)}
}

// readableBy is whether a user (uid, group ids gids) may read a file of this mode owned by fuid:fgid.
func readableBy(mode os.FileMode, fuid, fgid, uid int, gids []int) bool {
	if uid == 0 {
		return true
	}
	perm := mode.Perm()
	switch {
	case uid == fuid:
		return perm&0o400 != 0
	case containsInt(gids, fgid):
		return perm&0o040 != 0
	}
	return perm&0o004 != 0
}

func containsInt(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
