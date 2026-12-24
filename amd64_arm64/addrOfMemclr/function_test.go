package safecopy

import (
	"reflect"
	"runtime"
	"testing"
)

// memclr stands in for the upstream symbol whose address addrOfMemclr returns (upstream
// declaration: func memclr(ptr uintptr, n uintptr, fast bool) (fault uintptr, sig int32)). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func memclr(ptr uintptr, n uintptr, fast bool) (fault uintptr, sig int32) { return 0, 0 }

func TestAddrOfMemclr(t *testing.T) {
	addr := addrOfMemclr()
	if addr == 0 {
		t.Fatal("addrOfMemclr() = 0, want the address of memclr")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the memclr symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfMemclr.memclr"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfMemclr returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(memclr).Pointer(); internal == addr {
		t.Fatalf("addrOfMemclr() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfMemclr(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfMemclr(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfMemclr()
	}
	if addr == 0 {
		b.Fatal("addrOfMemclr() = 0")
	}
}
