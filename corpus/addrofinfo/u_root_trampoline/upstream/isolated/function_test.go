package trampoline

import (
	"reflect"
	"runtime"
	"testing"
)

// info stands in for the upstream symbol whose address addrOfInfo returns (upstream
// declaration: func info()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func info()  {  }

func TestAddrOfInfo(t *testing.T) {
	addr := addrOfInfo()
	if addr == 0 {
		t.Fatal("addrOfInfo() = 0, want the address of info")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the info symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64/addrOfInfo/isolated.info"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfInfo returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(info).Pointer(); internal == addr {
		t.Fatalf("addrOfInfo() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfInfo(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfInfo(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfInfo()
	}
	if addr == 0 {
		b.Fatal("addrOfInfo() = 0")
	}
}
