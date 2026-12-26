package trampoline

import (
	"reflect"
	"runtime"
	"testing"
)

// start stands in for the upstream symbol whose address addrOfStart returns (upstream
// declaration: func start()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func start()  {  }

func TestAddrOfStart(t *testing.T) {
	addr := addrOfStart()
	if addr == 0 {
		t.Fatal("addrOfStart() = 0, want the address of start")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the start symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64/addrOfStart/isolated.start"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfStart returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(start).Pointer(); internal == addr {
		t.Fatalf("addrOfStart() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfStart(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfStart(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfStart()
	}
	if addr == 0 {
		b.Fatal("addrOfStart() = 0")
	}
}
