package gorgonia

import "testing"

func Check(t *testing.T) {
	for _, x := range []int{0, 1, -1, 6, -6, 27, -27, 1<<32 + 7, -1 << 63, 1<<63 - 1} {
		for _, y := range []int{1, -1, 2, -7, 32, 1 << 34} {
			q, r := divmod(x, y)
			if q != x/y || r != x%y {
				t.Fatalf("divmod(%d,%d) got (%d,%d) want (%d,%d)", x, y, q, r, x/y, x%y)
			}
		}
	}
}
func Measure(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		divmod(i-282, 17)
	}
}
