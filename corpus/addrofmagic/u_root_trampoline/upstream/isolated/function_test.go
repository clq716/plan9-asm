package trampoline

import (
	"reflect"
	"runtime"
	"testing"
)

// magic stands in for the upstream symbol whose address addrOfMagic returns (upstream
// declaration: func magic()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func magic()  {  }

func TestAddrOfMagic(t *testing.T) {
	addr := addrOfMagic()
	if addr == 0 {
		t.Fatal("addrOfMagic() = 0, want the address of magic")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the magic symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64/addrOfMagic/isolated.magic"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfMagic returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(magic).Pointer(); internal == addr {
		t.Fatalf("addrOfMagic() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfMagic(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfMagic(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfMagic()
	}
	if addr == 0 {
		b.Fatal("addrOfMagic() = 0")
	}
}
