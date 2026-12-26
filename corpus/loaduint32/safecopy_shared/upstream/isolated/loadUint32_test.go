package safecopy

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

// Good-path test only: the fault path requires the gvisor signal handler
// (safecopy.Install) and would crash the process without it, so it is not
// exercised here.
func TestLoadUint32(t *testing.T) {
	var buf [16]byte
	binary.LittleEndian.PutUint32(buf[4:8], 0xDEADBEEF)
	val, sig := loadUint32(unsafe.Pointer(&buf[4]))
	if sig != 0 {
		t.Fatalf("sig = %d, want 0", sig)
	}
	if val != 0xDEADBEEF {
		t.Fatalf("val = %#x, want 0xDEADBEEF", val)
	}
	val, sig = loadUint32(unsafe.Pointer(&buf[0]))
	if sig != 0 || val != 0 {
		t.Fatalf("val=%#x sig=%d, want 0/0", val, sig)
	}
}

func BenchmarkLoadUint32(b *testing.B) {
	var buf [16]byte
	binary.LittleEndian.PutUint32(buf[4:8], 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		loadUint32(unsafe.Pointer(&buf[4]))
	}
}