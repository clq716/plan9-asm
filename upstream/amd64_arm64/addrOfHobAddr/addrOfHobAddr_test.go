package universalpayload

import (
	"testing"
	"unsafe"
)

// The corpus assembly references bare linker symbols
// ($hob_addr(SB), without the package middle dot), so the stand-in below is
// pinned to that exact linker name via go:linkname. Upstream defines the same
// symbol as a TEXT placeholder in trampoline_amd64.s / trampoline_arm64.s; the
// corpus slice only carries the address helper, so a data stand-in preserves
// the contract the helper exposes (a stable address of the symbol).
//
//go:linkname hob_addr hob_addr
var hob_addr uint64

func TestAddrOfHobAddr(t *testing.T) {
	want := uintptr(unsafe.Pointer(&hob_addr))
	got := addrOfHobAddr()
	if got != want {
		t.Fatalf("got %#x want %#x", got, want)
	}
	if again := addrOfHobAddr(); again != got {
		t.Fatalf("unstable: %#x vs %#x", again, got)
	}
}

func BenchmarkAddrOfHobAddr(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = addrOfHobAddr()
	}
}

var sink uintptr
