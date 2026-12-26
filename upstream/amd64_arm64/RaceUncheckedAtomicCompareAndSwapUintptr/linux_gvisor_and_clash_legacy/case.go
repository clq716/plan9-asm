package sync

import (
	"testing"
)

type Value = uintptr

func Check(t *testing.T) {
	t.Helper()

	for _, old := range []Value{0, 1, 17, ^Value(0)} {
		x := old
		if RaceUncheckedAtomicCompareAndSwapUintptr(&x, old+1, 123) || x != old {
			t.Fatalf("unexpected swap for %v", old)
		}
		if !RaceUncheckedAtomicCompareAndSwapUintptr(&x, old, 123) || x != 123 {
			t.Fatalf("swap failed for %v", old)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var p Value
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RaceUncheckedAtomicCompareAndSwapUintptr(&p, Value(i), Value(i+1))
	}
}
