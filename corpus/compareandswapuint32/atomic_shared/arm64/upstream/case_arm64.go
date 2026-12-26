package atomic

import (
	"testing"
)

type Value = uint32

func Check(t *testing.T) {
	t.Helper()

	for _, old := range []Value{0, 1, 17, ^Value(0)} {
		x := old
		if CompareAndSwapUint32(&x, old+1, 123) || x != old {
			t.Fatalf("unexpected swap for %v", old)
		}
		if !CompareAndSwapUint32(&x, old, 123) || x != 123 {
			t.Fatalf("swap failed for %v", old)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var p Value
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CompareAndSwapUint32(&p, Value(i), Value(i+1))
	}
}
