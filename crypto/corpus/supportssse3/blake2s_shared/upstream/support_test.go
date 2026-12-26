//go:build amd64

// Test of supportSSSE3: CPUID leaf 1 ECX bit 9. The verification host
// enumerates SSSE3 (its AVX2/SSSE3 kernels of this corpus pass on the same
// machine), so the probe must return true.
package blake2s

import "testing"

func TestSupportSSSE3(t *testing.T) {
	if !supportSSSE3() {
		t.Fatal("supportSSSE3 = false, want true (verification host enumerates SSSE3)")
	}
	if supportSSSE3() != supportSSSE3() {
		t.Fatal("probe not deterministic")
	}
}

func BenchmarkSupportSSSE3(b *testing.B) {
	for i := 0; i < b.N; i++ {
		supportSSSE3()
	}
}
