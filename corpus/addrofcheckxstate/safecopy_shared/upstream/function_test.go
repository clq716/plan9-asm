package safecopy

import (
	"testing"
	"unsafe"
)

var checkXstateCalls int

// checkXstate is the package symbol whose address addrOfCheckXstate_amd64.s
// loads (MOVQ $·checkXstate(SB), AX).
func checkXstate() { checkXstateCalls++ }

// fnval is the runtime layout of a Go func value: a pointer to {code, ...}.
type fnval struct{ fn uintptr }

// addrOfCheckXstate returns the entry address of checkXstate.
func TestAddrOfCheckXstate(t *testing.T) {
	addr := addrOfCheckXstate()
	if addr == 0 {
		t.Fatal("addrOfCheckXstate() = 0, want the entry address of checkXstate")
	}
	// Calling the returned address through a fabricated func value must run
	// checkXstate exactly once per call.
	fv := &fnval{fn: addr}
	f := *(*func())(unsafe.Pointer(&fv))
	before := checkXstateCalls
	f()
	if got := checkXstateCalls - before; got != 1 {
		t.Fatalf("calling %#x ran checkXstate %d times, want 1", addr, got)
	}
	f()
	if got := checkXstateCalls - before; got != 2 {
		t.Fatalf("calling %#x twice ran checkXstate %d times, want 2", addr, got)
	}
	if addr2 := addrOfCheckXstate(); addr2 != addr {
		t.Fatalf("addrOfCheckXstate() = %#x on second call, want %#x", addr2, addr)
	}
}

var addrSink uintptr

func BenchmarkAddrOfCheckXstate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		addrSink = addrOfCheckXstate()
	}
}
