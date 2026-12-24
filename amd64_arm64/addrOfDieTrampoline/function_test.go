package kvm

import (
	"reflect"
	"runtime"
	"testing"
)

// dieTrampoline stands in for the upstream symbol whose address addrOfDieTrampoline returns (upstream
// declaration: func dieTrampoline()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func dieTrampoline()  {  }

func TestAddrOfDieTrampoline(t *testing.T) {
	addr := addrOfDieTrampoline()
	if addr == 0 {
		t.Fatal("addrOfDieTrampoline() = 0, want the address of dieTrampoline")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the dieTrampoline symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfDieTrampoline.dieTrampoline"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfDieTrampoline returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(dieTrampoline).Pointer(); internal == addr {
		t.Fatalf("addrOfDieTrampoline() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfDieTrampoline(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfDieTrampoline(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfDieTrampoline()
	}
	if addr == 0 {
		b.Fatal("addrOfDieTrampoline() = 0")
	}
}
