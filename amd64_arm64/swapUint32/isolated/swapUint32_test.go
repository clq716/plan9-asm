package safecopy

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

// Good-path test only: fault handling requires the gvisor signal handler.
func TestSwapUint32(t *testing.T) {
	var buf [16]byte
	binary.LittleEndian.PutUint32(buf[4:8], 0x11223344)
	old, sig := swapUint32(unsafe.Pointer(&buf[4]), 0xCAFEBABE)
	if sig != 0 {
		t.Fatalf("sig = %d, want 0", sig)
	}
	if old != 0x11223344 {
		t.Fatalf("old = %#x, want 0x11223344", old)
	}
	if got := binary.LittleEndian.Uint32(buf[4:8]); got != 0xCAFEBABE {
		t.Fatalf("memory = %#x, want 0xCAFEBABE", got)
	}
	old, _ = swapUint32(unsafe.Pointer(&buf[4]), 0x11223344)
	if old != 0xCAFEBABE {
		t.Fatalf("second old = %#x, want 0xCAFEBABE", old)
	}
}

func BenchmarkSwapUint32(b *testing.B) {
	var buf [16]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swapUint32(unsafe.Pointer(&buf[4]), uint32(i))
	}
}
