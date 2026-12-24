package safecopy

import (
	"reflect"
	"runtime"
	"testing"
	"unsafe"
)

// swapUint64 stands in for the upstream symbol whose address addrOfSwapUint64 returns (upstream
// declaration: func swapUint64(ptr unsafe.Pointer, new uint64) (old uint64, sig int32)). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func swapUint64(ptr unsafe.Pointer, new uint64) (old uint64, sig int32) { return 0, 0 }

func TestAddrOfSwapUint64(t *testing.T) {
	addr := addrOfSwapUint64()
	if addr == 0 {
		t.Fatal("addrOfSwapUint64() = 0, want the address of swapUint64")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the swapUint64 symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfSwapUint64.swapUint64"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfSwapUint64 returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(swapUint64).Pointer(); internal == addr {
		t.Fatalf("addrOfSwapUint64() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfSwapUint64(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfSwapUint64(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfSwapUint64()
	}
	if addr == 0 {
		b.Fatal("addrOfSwapUint64() = 0")
	}
}
