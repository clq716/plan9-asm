package trampoline

import (
	"reflect"
	"runtime"
	"testing"
)

// entry stands in for the upstream symbol whose address addrOfEntry returns (upstream
// declaration: func entry()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func entry()  {  }

func TestAddrOfEntry(t *testing.T) {
	addr := addrOfEntry()
	if addr == 0 {
		t.Fatal("addrOfEntry() = 0, want the address of entry")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the entry symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64/addrOfEntry/isolated.entry"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfEntry returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(entry).Pointer(); internal == addr {
		t.Fatalf("addrOfEntry() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfEntry(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfEntry(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfEntry()
	}
	if addr == 0 {
		b.Fatal("addrOfEntry() = 0")
	}
}
