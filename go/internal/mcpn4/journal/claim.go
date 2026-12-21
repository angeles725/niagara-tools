package journal

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// ClaimRollback claims the rollback of batchID for this process, so that two servers on one state
// dir never both send it (#1785); release gives it up. The claim is a flock on
// rollback-<batch_id>.lock: the kernel drops it when its process ends, so a dead owner never holds
// it. The file stays: removing it would let two processes lock two files of one name. A value that
// is no batch id, or a state dir that does not exist, claims nothing: the journal checks that
// follow refuse it.
func (j *Journal) ClaimRollback(batchID any) (release func(), err error) {
	nothing := func() {}
	bid, ok := batchID.(string)
	if !ok || !batchIDPattern.MatchString(bid) {
		return nothing, nil
	}
	path := filepath.Join(filepath.Dir(j.Path), "rollback-"+bid+".lock")
	failed := func(why string) (func(), error) {
		return nil, toolError("nothing was sent: the rollback of batch " + bid + " could not be claimed: " + why)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if errors.Is(err, fs.ErrNotExist) {
		return nothing, nil
	}
	if err != nil {
		return failed(path + ": " + strerror.Text(err))
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return failed(path + ": " + strerror.Text(err))
	}
	if reason := safety.LooseFileReason(info); reason != "" {
		_ = f.Close()
		return failed(fmt.Sprintf("%s %s: run `chmod 600 %s` yourself or choose another --state-dir", path, reason, path))
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if errors.Is(err, syscall.EWOULDBLOCK) {
		owner, _ := io.ReadAll(f)
		_ = f.Close()
		who := strings.TrimSpace(string(owner))
		if who == "" {
			who = "a process that has not written its name yet"
		}
		return nil, toolError("a rollback of batch " + bid + " is already running (claimed by " + who + "): nothing " +
			"was sent; when it ends, read its result with n4_list_batches before you try again")
	}
	if err != nil {
		_ = f.Close()
		return failed(path + ": " + strerror.Text(err))
	}
	// Who owns it is only for the refusal message: a write that fails leaves the lock held all the same.
	if f.Truncate(0) == nil {
		fmt.Fprintf(f, "pid %d, since %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
	}
	return func() { _ = f.Close() }, nil
}
