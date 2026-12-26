//go:build linux && (amd64 || arm64)

package safecopy

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

// TestDispatchPaths covers the bulk-clear paths, which need both the CPU switch and fast=true.
func TestDispatchPaths(t *testing.T) {
	info, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Skip("cannot determine CPU capabilities")
	}
	first, _, _ := strings.Cut(string(info), "\n\n")
	bulk := false
	if runtime.GOARCH == "amd64" {
		for _, feature := range strings.Fields(first) {
			bulk = bulk || feature == "erms"
		}
	} else {
		// The assembly assumes 64-byte DC ZVA blocks. Arm and HiSilicon cores use that size.
		for _, line := range strings.Split(first, "\n") {
			key, value, _ := strings.Cut(line, ":")
			value = strings.TrimSpace(value)
			bulk = bulk || strings.TrimSpace(key) == "CPU implementer" && (value == "0x41" || value == "0x48")
		}
	}
	savedERMS, savedZVA := hasERMS, useZVA
	defer func() { hasERMS, useZVA = savedERMS, savedZVA }()
	for _, enabled := range []bool{false, true} {
		name := "baseline"
		if enabled {
			name = "bulk"
		}
		t.Run(name, func(t *testing.T) {
			if enabled && !bulk {
				t.Skip("no usable bulk-clear instruction")
			}
			hasERMS, useZVA = enabled, enabled
			for _, n := range []int{0, 1, 15, 16, 64, 255, 256, 257, 319, 320, 511, 1024, 2047, 2048, 4096, 5000, 32 << 20, 32<<20 + 333} {
				for _, off := range []int{0, 1, 8, 15, 16, 63, 64} {
					data := bytes.Repeat([]byte{0x5a}, off+n+80)
					want := bytes.Clone(data)
					clear(want[off : off+n])
					_, sig := memclr(uintptr(unsafe.Pointer(&data[off])), uintptr(n), true)
					runtime.KeepAlive(data)
					if sig != 0 {
						t.Fatalf("unexpected signal %d", sig)
					}
					if !bytes.Equal(data, want) {
						t.Fatalf("incorrect result at offset %d, length %d", off, n)
					}
				}
			}
		})
	}
}
