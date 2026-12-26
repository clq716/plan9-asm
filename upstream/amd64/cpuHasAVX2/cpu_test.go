//go:build gc && !noasm && !purego

// Test of the CPUID probe cpuHasAVX2. Fixed expectation for the verification
// host: the CPU enumerates AVX2 (see the AVX2 kernels of this corpus running
// on the same host; /proc/cpuinfo lists avx2), so the probe must return true.
package lz4block

import "testing"

func TestCPUHasAVX2(t *testing.T) {
	if !cpuHasAVX2() {
		t.Fatal("cpuHasAVX2 = false, want true (verification host enumerates AVX2)")
	}
}

func TestCPUHasAVX2Deterministic(t *testing.T) {
	if cpuHasAVX2() != cpuHasAVX2() {
		t.Fatal("probe not deterministic")
	}
}

func BenchmarkCPUHasAVX2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cpuHasAVX2()
	}
}
