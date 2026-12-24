package reg

import (
	"testing"
	"unsafe"
)

// Reference semantics: store the 64-bit value at addr. Write64 takes a full
// 64-bit address, so ordinary Go heap memory works.
func TestWrite64(t *testing.T) {
	var buf [8]uint64
	base := uint64(uintptr(unsafe.Pointer(&buf[0])))
	for i, v := range []uint64{0, 1, 0x8000000000000000, 0xFFFFFFFFFFFFFFFF, 0x1122334455667788} {
		Write64(uint64(base)+uint64(i*8), v)
		if got := buf[i]; got != v {
			t.Fatalf("slot %d: got %#x want %#x", i, got, v)
		}
	}
}

func BenchmarkWrite64(b *testing.B) {
	var buf [8]uint64
	base := uint64(uintptr(unsafe.Pointer(&buf[0])))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Write64(uint64(base), uint64(i))
	}
}
