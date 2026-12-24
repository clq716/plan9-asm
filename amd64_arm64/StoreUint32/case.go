package atomic

import (
	"testing"
)

type Value = uint32

func Check(t *testing.T) {
	t.Helper()

	for _, old := range []Value{0, 17, ^Value(0)} {
		for _, val := range []Value{0, 7, 23, ^Value(0)} {
			x := old
			want := val
			StoreUint32(&x, val)
			if x != want {
				t.Fatalf("old=%v operand=%v stored=%v want=%v", old, val, x, want)
			}
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var p Value = 71
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		StoreUint32(&p, Value(i))
	}
}
