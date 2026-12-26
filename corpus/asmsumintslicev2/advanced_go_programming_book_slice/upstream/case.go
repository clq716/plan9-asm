package slice

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	for _, n := range []int{0, 1, 2, 3, 31, 32, 33, 128} {
		x := make([]int, n)
		var want int
		for i := range x {
			x[i] = int(i - 11)
			want += x[i]
		}
		if got := AsmSumIntSliceV2(x); got != want {
			t.Fatalf("n=%d got %d want %d", n, got, want)
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	x := make([]int, 256)
	for i := range x {
		x[i] = int(i)
	}
	b.SetBytes(int64(8 * len(x)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AsmSumIntSliceV2(x)
	}
}
