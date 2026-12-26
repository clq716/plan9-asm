//go:build amd64

// Test of Cpuid(leaf, subleaf) (biscuit runtime wrapper): leaf 0 returns
// the vendor string bytes; results are stable and match Go internal CPUID
// expectations for x86 (max leaf >= 1).
package cpuidbiscuit

import (
	"testing"
)

func TestCpuid(t *testing.T) {
	// Leaf 0: EBX/EDX/ECX spell the vendor string
	a, b, c, d := Cpuid(0, 0)
	vendor := string([]byte{
		byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24),
		byte(d), byte(d >> 8), byte(d >> 16), byte(d >> 24),
		byte(c), byte(c >> 8), byte(c >> 16), byte(c >> 24),
	})
	if vendor != "GenuineIntel" && vendor != "AuthenticAMD" && vendor != "CentaurHaults" {
		t.Fatalf("leaf 0 vendor = %q, want a known x86 vendor", vendor)
	}
	// Stability
	a2, b2, c2, d2 := Cpuid(0, 0)
	if a2 != a || b2 != b || c2 != c || d2 != d {
		t.Fatalf("Cpuid(0,0) not stable: first=(%d,%#x,%#x,%#x) second=(%d,%#x,%#x,%#x)", a, b, c, d, a2, b2, c2, d2)
	}
	// Leaf 1: feature flags — SSE2 (bit 26 of EDX) and RDTSC (bit 4) must be set
	_, _, _, d1 := Cpuid(1, 0)
	if d1&(1<<4) == 0 || d1&(1<<26) == 0 {
		t.Fatalf("leaf 1 EDX = %#x, missing TSC/SSE2 base flags", d1)
	}
}

func BenchmarkCpuid(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Cpuid(0, 0)
	}
}
