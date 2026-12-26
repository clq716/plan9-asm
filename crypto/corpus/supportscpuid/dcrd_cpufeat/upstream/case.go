package cpufeat

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()
	if !supportsCPUID() {
		t.Fatal("expected CPUID support on amd64")
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		supportsCPUID()
	}
}
