//go:build windows

// common/atomicfile/atomicfile_windows.go

package atomicfile

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// The same limit cmd/go uses for a blocked rename on Windows.
const heldFor = 2 * time.Second

// sharingViolation is ERROR_SHARING_VIOLATION, which package syscall does not name.
const sharingViolation = syscall.Errno(32)

// A reader, a virus scanner or the indexer may hold the file open without FILE_SHARE_DELETE, so the rename is
// retried.
func replace(from, to string) error {
	deadline := time.Now().Add(heldFor)
	for pause := time.Millisecond; ; pause = min(2*pause, 100*time.Millisecond) {
		err := os.Rename(from, to)
		if err == nil || !held(err) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(pause)
	}
}

func held(err error) bool {
	return errors.Is(err, syscall.ERROR_ACCESS_DENIED) || errors.Is(err, sharingViolation)
}

// syncDir is a no-op: Windows cannot flush a directory handle.
func syncDir(string) error { return nil }
