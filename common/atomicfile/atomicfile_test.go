// common/atomicfile/atomicfile_test.go

package atomicfile_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/smegg99/s99base/common/atomicfile"
)

func TestAWriteReplacesTheFileWhole(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	if err := os.WriteFile(path, []byte("an older and longer body"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := atomicfile.Write(path, []byte("new")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "new" {
		t.Fatalf("read = %q, %v", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("folder = %v, %v; want the file alone", entries, err)
	}
}

func TestAFailedWriteKeepsTheOldFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(path, "kept")
	if err := os.WriteFile(inside, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := atomicfile.Write(path, []byte("new")); err == nil {
		t.Fatal("a file replaced a folder")
	}
	if got, err := os.ReadFile(inside); err != nil || string(got) != "old" {
		t.Errorf("folder contents = %q, %v", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("folder = %v, %v; want no part file", entries, err)
	}
	if err := atomicfile.Write(filepath.Join(dir, "absent", "data"), nil); err == nil {
		t.Error("a write into a missing folder succeeded")
	}
}

func TestReadersSeeOnlyWholeBodies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	old, next := bytes.Repeat([]byte("old"), 8192), bytes.Repeat([]byte("new"), 16384)
	if err := atomicfile.Write(path, old); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 5)
	for range 4 {
		go func() {
			<-start
			results <- readWhole(path, old, next)
		}()
	}
	go func() {
		<-start
		results <- writeInTurn(path, old, next)
	}()
	close(start)
	for range 5 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
}

func readWhole(path string, old, next []byte) error {
	for range 80 {
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(body, old) && !bytes.Equal(body, next) {
			return fmt.Errorf("a reader saw %d bytes", len(body))
		}
	}
	return nil
}

func writeInTurn(path string, old, next []byte) error {
	for i := range 30 {
		body := old
		if i%2 == 0 {
			body = next
		}
		if err := atomicfile.Write(path, body); err != nil {
			return err
		}
	}
	return nil
}
