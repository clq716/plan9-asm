package safecopy

import (
	"reflect"
	"runtime"
	"testing"
	"unsafe"
)

// swapUint32 stands in for the upstream symbol whose address addrOfSwapUint32 returns (upstream
// declaration: func swapUint32(ptr unsafe.Pointer, new uint32) (old uint32, sig int32)). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func swapUint32(ptr unsafe.Pointer, new uint32) (old uint32, sig int32) { return 0, 0 }

func TestAddrOfSwapUint32(t *testing.T) {
	addr := addrOfSwapUint32()
	if addr == 0 {
		t.Fatal("addrOfSwapUint32() = 0, want the address of swapUint32")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the swapUint32 symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfSwapUint32.swapUint32"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfSwapUint32 returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(swapUint32).Pointer(); internal == addr {
		t.Fatalf("addrOfSwapUint32() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfSwapUint32(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfSwapUint32(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfSwapUint32()
	}
	if addr == 0 {
		b.Fatal("addrOfSwapUint32() = 0")
	}
}
