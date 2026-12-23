package buildmodule

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// mirrorLockFile is the file of a mirror whose flock owns its modules/; it holds who has it. It is never
// removed: a run that waits on a removed file would lock an inode nobody else sees.
const mirrorLockFile = ".mirror-build.lock"

// msgMirrorInUse takes the mirror and its owner.
const (
	msgMirrorInUse      = "build.sh: the mirror %[1]s is in use by another build (%[2]s); run again when it has ended, or build against another mirror"
	msgMirrorLockFailed = "build.sh: cannot lock the mirror (%[1]s): %[2]s"
	noOwnerRecorded     = "owner not recorded"
)

// lockMirror makes this run the owner of the modules/ of the mirror at home until it ends, so no other run
// snapshots a jar this one has not verified, or puts one back over its work. The flock is the one of newretro's
// lock: the kernel drops it with the process, so a killed run blocks nobody. A mirror already owned is refused
// at once (exit 10), naming the owner.
func (b *build) lockMirror(home, run string) int {
	path := home + "/" + mirrorLockFile
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		b.warn(msgMirrorLockFailed, path, strerror.Text(err))
		return ExitFault
	}
	for {
		if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if errors.Is(err, syscall.EWOULDBLOCK) {
		owner, _ := io.ReadAll(f)
		_ = f.Close()
		who := strings.TrimSpace(string(owner))
		if who == "" {
			who = noOwnerRecorded
		}
		b.warn(msgMirrorInUse, home, who)
		return ExitEnv
	}
	if err != nil {
		_ = f.Close()
		b.warn(msgMirrorLockFailed, path, strerror.Text(err))
		return ExitFault
	}
	b.mirrorLock = f
	// Who owns it is only for the refusal message: a write that fails leaves the lock held all the same.
	if f.Truncate(0) == nil {
		fmt.Fprintf(f, "pid %d, %s, since %s\n", os.Getpid(), run, time.Now().UTC().Format(time.RFC3339))
	}
	return proceed
}

// unlockMirror gives the mirror up, when this run owns one.
func (b *build) unlockMirror() {
	if b.mirrorLock != nil {
		_ = b.mirrorLock.Close()
	}
}
