//go:build amd64

// Test of cpuidAsm(ax, cx uint32, out *[4]uint32): CPUID wrapper. Fixed
// expectations for the verification host.
package cpuidmain

import (
	"encoding/binary"
	"testing"
)

func TestCpuidAsmVendor(t *testing.T) {
	var out [4]uint32
	cpuidAsm(0, 0, &out)
	vendor := make([]byte, 12)
	binary.LittleEndian.PutUint32(vendor[0:], out[1])
	binary.LittleEndian.PutUint32(vendor[4:], out[3])
	binary.LittleEndian.PutUint32(vendor[8:], out[2])
	v := string(vendor)
	if v != "GenuineIntel" && v != "AuthenticAMD" {
		t.Fatalf("vendor = %q, want GenuineIntel or AuthenticAMD", v)
	}
	if out[0] < 1 {
		t.Fatalf("max leaf = %d, want >= 1", out[0])
	}
}

func TestCpuidAsmFeatures(t *testing.T) {
	var out [4]uint32
	cpuidAsm(1, 0, &out)
	if out[3]&(1<<26) == 0 {
		t.Fatal("EDX bit 26 (SSE2) not set, want set on x86-64")
	}
	if out[2]&1 == 0 {
		t.Fatal("ECX bit 0 (SSE3) not set, want set on the verification host")
	}
}

func BenchmarkCpuidAsm(b *testing.B) {
	var out [4]uint32
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cpuidAsm(1, 0, &out)
	}
}
