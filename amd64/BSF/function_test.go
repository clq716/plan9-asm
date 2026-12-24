package instr

import (
	"math/bits"
	"testing"
)

// BSF returns the index of the least significant set bit of n, or -1 when n
// is zero (BSFQ sets ZF, the assembly branches on it).
func TestBSF(t *testing.T) {
	cases := []struct {
		n    int64
		want int
	}{
		{0, -1},
		{1, 0},
		{2, 1},
		{3, 0},
		{4, 2},
		{8, 3},
		{0x100, 8},
		{1 << 40, 40},
		{-1 << 63, 63},
		{-1, 0},
		{math_MinInt64, 63},
	}
	for _, c := range cases {
		if got := BSF(c.n); got != c.want {
			t.Errorf("BSF(%#x) = %d, want %d", uint64(c.n), got, c.want)
		}
	}
	// Differential against math/bits over a deterministic sweep.
	x := uint64(0x9e3779b97f4a7c15)
	for i := 0; i < 2000; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		n := int64(x >> uint(i%64))
		want := bits.TrailingZeros64(uint64(n))
		if n == 0 {
			want = -1
		}
		if got := BSF(n); got != want {
			t.Fatalf("BSF(%#x) = %d, want %d", uint64(n), got, want)
		}
	}
}

const math_MinInt64 = -1 << 63

var bsfSink int

func BenchmarkBSF(b *testing.B) {
	for i := 0; i < b.N; i++ {
		bsfSink = BSF(int64(i) | 1<<40)
	}
}
