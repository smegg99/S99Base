// common/device/device.go

// Package device gives this device a name that stays the same.
package device

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/smegg99/s99base/common/atomicfile"
)

const maxHost = 120

// Name is this device's name, made once and kept in dir, so two data directories are two devices.
func Name(dir string) (string, error) {
	path := filepath.Join(dir, "device")
	body, err := os.ReadFile(path)
	if err == nil && strings.TrimSpace(string(body)) != "" {
		return strings.TrimSpace(string(body)), nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("device: %w", err)
	}
	host, _ := os.Hostname()
	var tag [3]byte
	if _, err := rand.Read(tag[:]); err != nil {
		return "", fmt.Errorf("device: %w", err)
	}
	name := hostPart(host) + "-" + hex.EncodeToString(tag[:])
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("device: %w", err)
	}
	if err := atomicfile.Write(path, []byte(name+"\n")); err != nil {
		return "", fmt.Errorf("device: %w", err)
	}
	return name, nil
}

// The name must be safe in a file and in a label, so separators and control characters are replaced.
func hostPart(host string) string {
	host = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r < 0x20 || r == 0x7f {
			return '_'
		}
		return r
	}, strings.TrimSpace(host))
	host = strings.TrimLeft(host, ".")
	for len(host) > maxHost {
		_, size := utf8.DecodeLastRuneInString(host)
		host = host[:len(host)-size]
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return "_"
	}
	return host
}
