//go:build amd64

// Test of Cpuid(leaf, subleaf) (huatuo cpuutil wrapper): same CPUID
// semantics as the biscuit variant.
package cpuutil

import (
	"testing"
)

func TestCpuid(t *testing.T) {
	a, b, c, d := Cpuid(0, 0)
	vendor := string([]byte{
		byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24),
		byte(d), byte(d >> 8), byte(d >> 16), byte(d >> 24),
		byte(c), byte(c >> 8), byte(c >> 16), byte(c >> 24),
	})
	if vendor != "GenuineIntel" && vendor != "AuthenticAMD" && vendor != "CentaurHaults" {
		t.Fatalf("leaf 0 vendor = %q, want a known x86 vendor", vendor)
	}
	a2, b2, c2, d2 := Cpuid(0, 0)
	if a2 != a || b2 != b || c2 != c || d2 != d {
		t.Fatalf("Cpuid(0,0) not stable: first=(%d,%#x,%#x,%#x) second=(%d,%#x,%#x,%#x)", a, b, c, d, a2, b2, c2, d2)
	}
}

func BenchmarkCpuid(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Cpuid(0, 0)
	}
}
