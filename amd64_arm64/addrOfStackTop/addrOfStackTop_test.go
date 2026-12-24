package universalpayload

import (
	"testing"
	"unsafe"
)

// The corpus assembly references bare linker symbols
// ($stack_top(SB), without the package middle dot), so the stand-in below is
// pinned to that exact linker name via go:linkname. Upstream defines the same
// symbol as a TEXT placeholder in trampoline_amd64.s / trampoline_arm64.s; the
// corpus slice only carries the address helper, so a data stand-in preserves
// the contract the helper exposes (a stable address of the symbol).
//
//go:linkname stack_top stack_top
var stack_top uint64

func TestAddrOfStackTop(t *testing.T) {
	want := uintptr(unsafe.Pointer(&stack_top))
	got := addrOfStackTop()
	if got != want {
		t.Fatalf("got %#x want %#x", got, want)
	}
	if again := addrOfStackTop(); again != got {
		t.Fatalf("unstable: %#x vs %#x", again, got)
	}
}

func BenchmarkAddrOfStackTop(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = addrOfStackTop()
	}
}

var sink uintptr
