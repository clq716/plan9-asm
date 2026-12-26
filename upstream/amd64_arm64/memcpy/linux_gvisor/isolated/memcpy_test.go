package safecopy

import (
	"testing"
	"unsafe"
)

// Good-path test only: fault reporting requires the gvisor signal handler
// (safecopy.Install) and would fatal the process without it.
func TestMemcpy(t *testing.T) {
	for _, n := range []uintptr{0, 1, 2, 3, 4, 5, 7, 8, 9, 16, 17, 32, 63, 64, 100, 4096} {
		src := make([]byte, n+64)
		dst := make([]byte, n+64)
		for i := range src {
			src[i] = byte(i * 31 % 256)
		}
		_, sig := memcpy(uintptr(unsafe.Pointer(&dst[8])), uintptr(unsafe.Pointer(&src[8])), n)
		// Note: the asm only writes the fault slot on the fault path (via the
		// gvisor signal handler); on success only sig==0 is guaranteed, so the
		// fault value is not asserted here.
		if sig != 0 {
			t.Fatalf("n=%d: sig = %d, want 0", n, sig)
		}
		for i := uintptr(0); i < n; i++ {
			if dst[8+i] != src[8+i] {
				t.Fatalf("n=%d: dst[%d] = %d, want %d", n, i, dst[8+i], src[8+i])
			}
		}
		for i := uintptr(0); i < 8; i++ {
			if dst[i] != 0 {
				t.Fatalf("n=%d: prefix dst[%d] clobbered", n, i)
			}
		}
	}
	src := make([]byte, 100000)
	for i := range src {
		src[i] = byte(i)
	}
	dst := make([]byte, 100000)
	memcpy(uintptr(unsafe.Pointer(&dst[0])), uintptr(unsafe.Pointer(&src[0])), 100000)
	for i := range src {
		if dst[i] != src[i] {
			t.Fatalf("big block differs at %d", i)
		}
	}
}

func BenchmarkMemcpy(b *testing.B) {
	src := make([]byte, 4096)
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		memcpy(uintptr(unsafe.Pointer(&dst[0])), uintptr(unsafe.Pointer(&src[0])), 4096)
	}
}