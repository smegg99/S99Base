// common/atomicfile/atomicfile.go

// Package atomicfile replaces a file whole, so a reader or a crash sees the old contents or the new, never a part.
package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Write replaces path with data, readable only by this user, and can fail after the new file is in place.
func Write(path string, data []byte) error {
	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, ".atomicfile-*")
	if err != nil {
		return fmt.Errorf("atomicfile: create in %s: %w", dir, err)
	}
	// After the rename the temporary name is gone, so this removes only what a failed write left.
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("atomicfile: write %s: %w", path, err)
	}
	if err := replace(file.Name(), path); err != nil {
		return fmt.Errorf("atomicfile: replace %s: %w", path, err)
	}
	if err := syncDir(dir); err != nil {
		return fmt.Errorf("atomicfile: sync %s: %w", dir, err)
	}
	return nil
}
