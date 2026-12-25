package atomicbitops

import (
	"testing"
)

type Value = uint32

var arm64HasATOMICS bool // Use the original ARM64 baseline path.

func Check(t *testing.T) {
	t.Helper()

	values := []Value{0, 1, 23, 0xf0f0f0f0, ^Value(0), ^Value(0) >> 1}
	for _, old := range values {
		for _, mask := range values {
			x := old
			want := old ^ mask
			xorUint32(&x, mask)
			if x != want {
				t.Fatalf("input=%x mask=%x got=%x want=%x", old, mask, x, want)
			}
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var x Value = 0x55555555
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorUint32(&x, Value(i))
	}
}
