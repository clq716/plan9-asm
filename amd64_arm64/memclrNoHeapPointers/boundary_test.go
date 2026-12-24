//go:build linux && (amd64 || arm64)

package runtime

import (
	"bytes"
	"testing"
	"unsafe"
)

// TestBoundaryInputs covers the loop thresholds and the 32 MiB non-temporal path.
func TestBoundaryInputs(t *testing.T) {
	for _, n := range []int{257, 319, 320, 511, 512, 513, 2047, 2048, 2049, 5000, 32<<20 - 1, 32 << 20, 32<<20 + 333} {
		for _, off := range []int{0, 1, 31, 32} {
			data := bytes.Repeat([]byte{0x5a}, off+n+64)
			memclrNoHeapPointers(unsafe.Pointer(&data[off]), uintptr(n))
			if bytes.Count(data[off:off+n], []byte{0}) != n || bytes.Count(data[:off], []byte{0x5a}) != off || bytes.Count(data[off+n:], []byte{0x5a}) != 64 {
				t.Fatalf("incorrect result at offset %d, length %d", off, n)
			}
		}
	}
}
