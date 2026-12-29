//go:build windows

// common/atomicfile/atomicfile_windows_test.go

package atomicfile_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smegg99/s99base/common/atomicfile"
)

func TestAnOpenReaderOnlyDelaysTheWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	if err := atomicfile.Write(path, []byte("old")); err != nil {
		t.Fatalf("first write: %v", err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	time.AfterFunc(100*time.Millisecond, func() { _ = reader.Close() })
	if err := atomicfile.Write(path, []byte("new")); err != nil {
		t.Fatalf("write over an open file: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "new" {
		t.Errorf("read = %q, %v", got, err)
	}
}
