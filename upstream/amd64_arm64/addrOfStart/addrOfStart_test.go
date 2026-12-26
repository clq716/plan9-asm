package universalpayload

import (
	"testing"
	"unsafe"
)

// The corpus assembly references bare linker symbols
// ($trampoline_start(SB), without the package middle dot), so the stand-in below is
// pinned to that exact linker name via go:linkname. Upstream defines the same
// symbol as a TEXT placeholder in trampoline_amd64.s / trampoline_arm64.s; the
// corpus slice only carries the address helper, so a data stand-in preserves
// the contract the helper exposes (a stable address of the symbol).
//
//go:linkname trampoline_start trampoline_start
var trampoline_start uint64

func TestAddrOfStart(t *testing.T) {
	want := uintptr(unsafe.Pointer(&trampoline_start))
	got := addrOfStart()
	if got != want {
		t.Fatalf("got %#x want %#x", got, want)
	}
	if again := addrOfStart(); again != got {
		t.Fatalf("unstable: %#x vs %#x", again, got)
	}
}

func BenchmarkAddrOfStart(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = addrOfStart()
	}
}

var sink uintptr
