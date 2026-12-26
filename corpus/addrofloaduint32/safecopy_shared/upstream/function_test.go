package safecopy

import (
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

// loadUint32 is the symbol whose address addrOfLoadUint32 reports. The
// signature is the one upstream declares in gvisor
// pkg/safecopy/safecopy_unsafe.go; the body only has to exist so the symbol
// resolves, the assembly never calls it.
func loadUint32(ptr unsafe.Pointer) (val uint32, sig int32) {
	return 0, 0
}

func TestAddrOfLoadUint32(t *testing.T) {
	addr := addrOfLoadUint32()
	if addr == 0 {
		t.Fatal("addrOfLoadUint32 returned 0")
	}
	f := runtime.FuncForPC(addr)
	if f == nil {
		t.Fatalf("no function covers address %#x", addr)
	}
	want := runtime.FuncForPC(reflect.ValueOf(loadUint32).Pointer()).Name()
	if got := f.Name(); got != want {
		t.Fatalf("address %#x belongs to %q, want %q", addr, got, want)
	}
	if !strings.HasSuffix(f.Name(), ".loadUint32") {
		t.Fatalf("address %#x belongs to %q, want the loadUint32 symbol", addr, f.Name())
	}
	if again := addrOfLoadUint32(); again != addr {
		t.Fatalf("address is not stable: %#x then %#x", addr, again)
	}
}

func BenchmarkAddrOfLoadUint32(b *testing.B) {
	var sink uintptr
	for i := 0; i < b.N; i++ {
		sink = addrOfLoadUint32()
	}
	_ = sink
}
