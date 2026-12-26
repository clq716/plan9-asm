package atomic

import (
	"testing"
	"unsafe"
)

var target int32

func Check(t *testing.T) {
	t.Helper()

	var p unsafe.Pointer
	addr := unsafe.Pointer(&target)
	StorepNoWB(unsafe.Pointer(&p), addr)
	if p != addr {
		t.Fatal("unexpected stored pointer")
	}
	StorepNoWB(unsafe.Pointer(&p), nil)
	if p != nil {
		t.Fatal("expected nil after reset")
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var p unsafe.Pointer
	addr := unsafe.Pointer(&target)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		StorepNoWB(unsafe.Pointer(&p), addr)
	}
}
