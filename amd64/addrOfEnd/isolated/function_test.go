package trampoline

import (
	"reflect"
	"runtime"
	"testing"
)

// end stands in for the upstream symbol whose address addrOfEnd returns (upstream
// declaration: func end()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func end()  {  }

func TestAddrOfEnd(t *testing.T) {
	addr := addrOfEnd()
	if addr == 0 {
		t.Fatal("addrOfEnd() = 0, want the address of end")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the end symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64/addrOfEnd/isolated.end"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfEnd returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(end).Pointer(); internal == addr {
		t.Fatalf("addrOfEnd() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfEnd(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfEnd(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfEnd()
	}
	if addr == 0 {
		b.Fatal("addrOfEnd() = 0")
	}
}
