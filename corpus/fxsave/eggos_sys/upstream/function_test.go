//go:build amd64

package sys

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"
)

// alignedFXSAVE returns a 16-byte aligned 512-byte FXSAVE area inside a heap
// buffer whose surrounding bytes hold fill, so that writes outside the area
// can be detected. FXSAVE #GPs on a misaligned address.
func alignedFXSAVE(fill byte) (area, before, after []byte) {
	raw := make([]byte, 512+16)
	for i := range raw {
		raw[i] = fill
	}
	off := int(-uintptr(unsafe.Pointer(&raw[0])) & 15)
	return raw[off : off+512], raw[:off], raw[off+512:]
}

func TestFxsave(t *testing.T) {
	area, before, after := alignedFXSAVE(0xAA)
	Fxsave(uintptr(unsafe.Pointer(&area[0])))

	t.Logf("FXSAVE header: %x", area[:32])
	// x86 reset values, which the kernel installs for every thread and which
	// a pure Go process never changes: FCW 0x037F (all exceptions masked,
	// extended precision, round to nearest) and MXCSR 0x1F80 (all exceptions
	// masked, round to nearest). FSW and FTW are 0 because no x87 instruction
	// has run.
	if fcw := binary.LittleEndian.Uint16(area[0:2]); fcw != 0x037F {
		t.Errorf("FCW = %#04x, want 0x037f", fcw)
	}
	if fsw := binary.LittleEndian.Uint16(area[2:4]); fsw != 0 {
		t.Errorf("FSW = %#04x, want 0", fsw)
	}
	if ftw := area[4]; ftw != 0 {
		t.Errorf("FTW = %#02x, want 0", ftw)
	}
	// MXCSR control bits: the six exception masks set (bits 7-12), round to
	// nearest, DAZ and FZ clear, i.e. 0x1F80. The sticky exception flags in
	// bits 0-5 record whatever ran on this thread before the test (this
	// machine starts with IE set), so they are masked off.
	const mxcsrControl = 0xFFC0
	if mxcsr := binary.LittleEndian.Uint32(area[24:28]); mxcsr&mxcsrControl != 0x1F80 || mxcsr>>16 != 0 {
		t.Errorf("MXCSR = %#08x: control bits = %#04x, want 0x1f80", mxcsr, mxcsr&mxcsrControl)
	}

	// FXSAVE only reads the FPU state, so a second call must reproduce the
	// control and status header, and nothing outside the 512-byte area may be
	// written.
	area2, _, _ := alignedFXSAVE(0x55)
	Fxsave(uintptr(unsafe.Pointer(&area2[0])))
	if !bytes.Equal(area[:32], area2[:32]) {
		t.Errorf("header differs between two calls: %x vs %x", area[:32], area2[:32])
	}
	for i, v := range before {
		if v != 0xAA {
			t.Fatalf("byte %d before the FXSAVE area was overwritten", i)
		}
	}
	for i, v := range after {
		if v != 0xAA {
			t.Fatalf("byte %d after the FXSAVE area was overwritten", i)
		}
	}
}

func BenchmarkFxsave(b *testing.B) {
	area, _, _ := alignedFXSAVE(0)
	b.SetBytes(512)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Fxsave(uintptr(unsafe.Pointer(&area[0])))
	}
}
