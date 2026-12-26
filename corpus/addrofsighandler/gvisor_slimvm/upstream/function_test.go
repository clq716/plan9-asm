//go:build amd64

package slimvm

import (
	"reflect"
	"runtime"
	"testing"
)

// sighandler stands in for the upstream handler entry whose address the assembly
// takes. The corpus slice only carries the address stub; a distinctive body
// keeps the symbol unique and lets the test observe it being called.
func sighandler() {
	sighandlerCalls += 0x51
}

var sighandlerCalls uint64

// The assembly loads "$·sighandler(SB)", which is the ABI0 entry of the symbol,
// i.e. the function body itself. A Go func value points at the ABIInternal
// wrapper the compiler generates for it, so the two addresses differ.
func TestAddrOfSighandler(t *testing.T) {
	const want = "plan9.local/amd64/addrOfSighandler.sighandler"

	addr := addrOfSighandler()
	f := runtime.FuncForPC(addr)
	if f == nil {
		t.Fatalf("addrOfSighandler() = %#x is not a Go function address", addr)
	}
	if name := f.Name(); name != want {
		t.Errorf("symbol at %#x is %q, want %q", addr, name, want)
	}
	if entry := f.Entry(); entry != addr {
		t.Errorf("addrOfSighandler() = %#x, want the entry %#x of %s", addr, entry, want)
	}
	if wrapper := reflect.ValueOf(sighandler).Pointer(); wrapper == addr {
		t.Errorf("addrOfSighandler() = %#x is the ABIInternal wrapper, want the ABI0 entry", addr)
	}

	before := sighandlerCalls
	sighandler()
	if sighandlerCalls != before+0x51 {
		t.Errorf("sighandler() did not run: calls = %d, want %d", sighandlerCalls, before+0x51)
	}
}

var addrOfSighandlerSink uintptr

func BenchmarkAddrOfSighandler(b *testing.B) {
	for i := 0; i < b.N; i++ {
		addrOfSighandlerSink = addrOfSighandler()
	}
}
