// common/device/device_test.go

package device_test

import (
	"strings"
	"testing"

	"github.com/smegg99/s99base/common/device"
)

func TestNameIsMadeOnceAndKept(t *testing.T) {
	one, two := t.TempDir(), t.TempDir()
	first, err := device.Name(one)
	if err != nil || first == "" || strings.ContainsAny(first, "/\\") {
		t.Fatalf("Name = %q, %v", first, err)
	}
	again, err := device.Name(one)
	if err != nil || again != first {
		t.Errorf("Name again = %q, %v; want %q", again, err, first)
	}
	other, err := device.Name(two)
	if err != nil || other == first {
		t.Errorf("another data directory's name = %q, %v; want its own", other, err)
	}
}
