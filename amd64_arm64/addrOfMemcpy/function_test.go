package safecopy

import (
	"reflect"
	"runtime"
	"testing"
)

// memcpy stands in for the upstream symbol whose address addrOfMemcpy returns (upstream
// declaration: func memcpy(dst, src uintptr, n uintptr) (fault uintptr, sig int32)). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func memcpy(dst, src uintptr, n uintptr) (fault uintptr, sig int32) { return 0, 0 }

func TestAddrOfMemcpy(t *testing.T) {
	addr := addrOfMemcpy()
	if addr == 0 {
		t.Fatal("addrOfMemcpy() = 0, want the address of memcpy")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the memcpy symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfMemcpy.memcpy"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfMemcpy returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(memcpy).Pointer(); internal == addr {
		t.Fatalf("addrOfMemcpy() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfMemcpy(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfMemcpy(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfMemcpy()
	}
	if addr == 0 {
		b.Fatal("addrOfMemcpy() = 0")
	}
}
