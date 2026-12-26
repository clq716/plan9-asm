package safecopy

import (
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

// compareAndSwapUint32 is the symbol whose address addrOfCompareAndSwapUint32
// reports. The signature is the one upstream declares in
// gvisor pkg/safecopy/safecopy_unsafe.go; the body only has to exist so the
// symbol resolves, the assembly never calls it.
func compareAndSwapUint32(ptr unsafe.Pointer, old, new uint32) (prev uint32, sig int32) {
	return old, 0
}

func TestAddrOfCompareAndSwapUint32(t *testing.T) {
	addr := addrOfCompareAndSwapUint32()
	if addr == 0 {
		t.Fatal("addrOfCompareAndSwapUint32 returned 0")
	}
	f := runtime.FuncForPC(addr)
	if f == nil {
		t.Fatalf("no function covers address %#x", addr)
	}
	want := runtime.FuncForPC(reflect.ValueOf(compareAndSwapUint32).Pointer()).Name()
	if got := f.Name(); got != want {
		t.Fatalf("address %#x belongs to %q, want %q", addr, got, want)
	}
	if !strings.HasSuffix(f.Name(), ".compareAndSwapUint32") {
		t.Fatalf("address %#x belongs to %q, want the compareAndSwapUint32 symbol", addr, f.Name())
	}
	if again := addrOfCompareAndSwapUint32(); again != addr {
		t.Fatalf("address is not stable: %#x then %#x", addr, again)
	}
}

func BenchmarkAddrOfCompareAndSwapUint32(b *testing.B) {
	var sink uintptr
	for i := 0; i < b.N; i++ {
		sink = addrOfCompareAndSwapUint32()
	}
	_ = sink
}
