package cpufeat

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	// CPUID leaf 0 consistently reports a vendor and the maximum basic leaf.
	maxLeaf, x, y, z := cpuid(0, 0)
	a, b, c, d := cpuid(0, 0)
	if maxLeaf < 1 || x|y|z == 0 || a != maxLeaf || b != x || c != y || d != z {
		t.Fatal("invalid or inconsistent CPUID(0)")
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cpuid(0, 0)
	}
}
