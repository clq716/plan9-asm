//go:build amd64 || arm64

// Test of runtimeEnableWriteBarrier(): reads the runtime writeBarrier flag
// dword. Expectations: repeated calls return the same bool value.
package lscq

import (
	"testing"
)

func TestRuntimeEnableWriteBarrier(t *testing.T) {
	v1 := runtimeEnableWriteBarrier()
	v2 := runtimeEnableWriteBarrier()
	if v1 != v2 {
		t.Fatalf("unstable across calls: %v vs %v", v1, v2)
	}
}

func BenchmarkRuntimeEnableWriteBarrier(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runtimeEnableWriteBarrier()
	}
}
