package safecopy

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

// Good-path test only: fault handling requires the gvisor signal handler.
func TestSwapUint64(t *testing.T) {
	var buf [16]byte
	binary.LittleEndian.PutUint64(buf[4:12], 0x1122334455667788)
	old, sig := swapUint64(unsafe.Pointer(&buf[4]), 0xFEEDFACE12345678)
	if sig != 0 {
		t.Fatalf("sig = %d, want 0", sig)
	}
	if old != 0x1122334455667788 {
		t.Fatalf("old = %#x, want 0x1122334455667788", old)
	}
	if got := binary.LittleEndian.Uint64(buf[4:12]); got != 0xFEEDFACE12345678 {
		t.Fatalf("memory = %#x, want 0xFEEDFACE12345678", got)
	}
}

func BenchmarkSwapUint64(b *testing.B) {
	var buf [16]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swapUint64(unsafe.Pointer(&buf[4]), uint64(i))
	}
}
