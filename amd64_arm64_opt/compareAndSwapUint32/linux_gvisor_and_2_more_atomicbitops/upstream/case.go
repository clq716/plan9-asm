package atomicbitops

import (
	"testing"
)

type Value = uint32

var arm64HasATOMICS bool // Use the original ARM64 baseline path.

func Check(t *testing.T) {
	t.Helper()

	for _, want := range []Value{0, 1, 9, 0x80808080, ^Value(0)} {
		x := want
		if got := compareAndSwapUint32(&x, want+1, 23); got != want || x != want {
			t.Fatalf("mismatch: old=%d got=%d stored=%d", want, got, x)
		}
		if got := compareAndSwapUint32(&x, want, 23); got != want || x != 23 {
			t.Fatalf("match: old=%d got=%d stored=%d", want, got, x)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var x Value
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compareAndSwapUint32(&x, Value(i), Value(i+1))
	}
}
