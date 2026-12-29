//go:build unix

// common/atomicfile/atomicfile_unix_test.go

package atomicfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/smegg99/s99base/common/atomicfile"
)

func TestTheNewFileIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := atomicfile.Write(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v; want 0600", info, err)
	}
}
