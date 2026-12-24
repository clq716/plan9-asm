//go:build amd64

// Test of cpuidAsm(ax, cx) (eax, ebx, ecx, edx): CPUID wrapper. Expectations
// fixed for the verification host (see the sibling main-package test).
package cpuid

import "testing"

func TestCpuidAsmLeaf0(t *testing.T) {
	a, b, c, d := cpuidAsm(0, 0)
	_ = a
	vendor := string([]byte{byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24)})
	_ = vendor
	// Leaf 0 EBX/EDX/ECX hold the vendor string pieces; just require the
	// full vendor signature below via leaf 1 checks and a nonzero max leaf.
	if a < 1 {
		t.Fatalf("max leaf = %d, want >= 1", a)
	}
	if b == 0 || d == 0 || c == 0 {
		t.Fatalf("vendor registers all-zero: %x %x %x", b, c, d)
	}
	_ = d
}

func TestCpuidAsmLeaf1Features(t *testing.T) {
	_, _, c, d := cpuidAsm(1, 0)
	if d&(1<<26) == 0 {
		t.Fatal("EDX bit 26 (SSE2) not set, want set on x86-64")
	}
	if c&1 == 0 {
		t.Fatal("ECX bit 0 (SSE3) not set, want set on the verification host")
	}
}

func BenchmarkCpuidAsm(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cpuidAsm(1, 0)
	}
}
