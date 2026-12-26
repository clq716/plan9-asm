package atomic

import (
	"testing"
)

type Value = uint64

func Check(t *testing.T) {
	t.Helper()

	for _, old := range []Value{0, 17, ^Value(0)} {
		x := old
		if got := SwapUint64(&x, 5); got != old || x != 5 {
			t.Fatalf("old=%v result=%v stored=%v", old, got, x)
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var p Value = 71
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SwapUint64(&p, Value(i))
	}
}
