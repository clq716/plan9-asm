//go:build gc && !noasm && !purego

// Test of the CPUID probe cpuHasPrefetchW (CPUID.80000001H:ECX.PRFCHW).
// Fixed expectation for the verification host: the probe (CPUID
// 80000001H:ECX bit 8) reports true on this CPU (measured remotely;
// /proc/cpuinfo flags do not enumerate prefetchw but the CPUID bit is set).
package lz4block

import "testing"

func TestCPUHasPrefetchW(t *testing.T) {
	if !cpuHasPrefetchW() {
		t.Fatal("cpuHasPrefetchW = false, want true (verification host enumerates PRFCHW)")
	}
}

func TestCPUHasPrefetchWDeterministic(t *testing.T) {
	if cpuHasPrefetchW() != cpuHasPrefetchW() {
		t.Fatal("probe not deterministic")
	}
}

func BenchmarkCPUHasPrefetchW(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cpuHasPrefetchW()
	}
}
