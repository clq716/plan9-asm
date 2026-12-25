package mem

import (
	"os"
	"syscall"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: countPair4}}

// TestPortHuge counts more than 2^32 blocks of the main loop, 256 GB of zeros, which is
// more than a 32-bit lane can hold. All pages are the kernel's zero page, so this
// needs address space and up to 20 seconds, but no memory. Run it with PORT_HUGE=1.
func TestPortHuge(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	const n = 64<<32 + 2*64
	b, err := syscall.Mmap(-1, 0, n, syscall.PROT_READ, syscall.MAP_ANON|syscall.MAP_PRIVATE|syscall.MAP_NORESERVE)
	if err != nil {
		t.Skip(err)
	}
	defer syscall.Munmap(b)
	syscall.Madvise(b, 14) // MADV_HUGEPAGE
	if got := countPair4(b); got != n/portW-1 {
		t.Fatalf("got %d want %d", got, n/portW-1)
	}
}
