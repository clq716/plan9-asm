package delta

import (
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortAddress puts the offsets at an address whose low 32 bits are small.
// The quick check of the lengths must not mistake them for the OR of the
// lengths: sums that reach 2^31 between two multiples of four would be missed.
func TestPortAddress(t *testing.T) {
	golden.Require(t, impls)
	const size, noReplace = 1 << 16, 0x100000 // MAP_FIXED_NOREPLACE
	var page unsafe.Pointer
	for hi := uintptr(0x10); page == nil; hi++ {
		if hi == 0x40 {
			t.Skip("no free address")
		}
		at := hi << 32
		p, _, _ := syscall.Syscall6(syscall.SYS_MMAP, at, size, syscall.PROT_READ|syscall.PROT_WRITE,
			syscall.MAP_ANON|syscall.MAP_PRIVATE|noReplace, ^uintptr(0), 0)
		if p == at {
			page = *(*unsafe.Pointer)(unsafe.Pointer(&p))
			defer syscall.Syscall(syscall.SYS_MUNMAP, at, size, 0)
		}
	}
	for _, n := range []int{16, 23, 39} {
		offsets, want := unsafe.Slice((*uint32)(page), n+1), make([]uint32, n+1)
		for at := 1; at < n-1; at++ {
			lengths := make([]int32, n)
			lengths[0], lengths[at], lengths[at+1] = 1<<31-1, 1, -1<<31
			wantLast, wantInvalid, wantLarge := refLengths(want, lengths)
			last, invalid, large := decodeByteArrayLengths(offsets, lengths)
			if last != wantLast || invalid != wantInvalid || large != wantLarge {
				t.Fatalf("n=%d at=%d: got %d %d %v, want %d %d %v", n, at, last, invalid, large, wantLast, wantInvalid, wantLarge)
			}
			if d := golden.Diff(offsets, want); d != "" {
				t.Fatalf("n=%d at=%d: %s", n, at, d)
			}
		}
	}
}
