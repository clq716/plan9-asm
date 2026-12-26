package instr

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	for _, n := range []int{0, 1, 2, 3, 31, 32, 33, 128} {
		x := make([]int64, n)
		var want int64
		for i := range x {
			x[i] = int64(i - 11)
			want += x[i]
		}
		if got := Sum2(x); got != want {
			t.Fatalf("n=%d got %d want %d", n, got, want)
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	x := make([]int64, 256)
	for i := range x {
		x[i] = int64(i)
	}
	b.SetBytes(int64(8 * len(x)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Sum2(x)
	}
}
