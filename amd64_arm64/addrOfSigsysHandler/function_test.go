package kvm

import (
	"reflect"
	"runtime"
	"testing"
)

// sigsysHandler stands in for the upstream symbol whose address addrOfSigsysHandler returns (upstream
// declaration: func sigsysHandler()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func sigsysHandler()  {  }

func TestAddrOfSigsysHandler(t *testing.T) {
	addr := addrOfSigsysHandler()
	if addr == 0 {
		t.Fatal("addrOfSigsysHandler() = 0, want the address of sigsysHandler")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the sigsysHandler symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfSigsysHandler.sigsysHandler"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfSigsysHandler returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(sigsysHandler).Pointer(); internal == addr {
		t.Fatalf("addrOfSigsysHandler() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfSigsysHandler(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfSigsysHandler(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfSigsysHandler()
	}
	if addr == 0 {
		b.Fatal("addrOfSigsysHandler() = 0")
	}
}
