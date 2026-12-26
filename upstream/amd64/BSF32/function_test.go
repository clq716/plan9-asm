package instr

import (
	"math/bits"
	"testing"
)

// BSF32 returns the index of the least significant set bit of n, or -1 when n
// is zero (BSFL sets ZF, the assembly branches on it).
func TestBSF32(t *testing.T) {
	cases := []struct {
		n    int32
		want int32
	}{
		{0, -1},
		{1, 0},
		{2, 1},
		{3, 0},
		{4, 2},
		{0x10000, 16},
		{-1 << 31, 31},
		{-1, 0},
		{0x7fffffff, 0},
	}
	for _, c := range cases {
		if got := BSF32(c.n); got != c.want {
			t.Errorf("BSF32(%#x) = %d, want %d", uint32(c.n), got, c.want)
		}
	}
	// Differential against math/bits over a deterministic sweep.
	x := uint32(0x9e3779b9)
	for i := 0; i < 2000; i++ {
		x = x*1664525 + 1013904223
		n := int32(x >> uint(i%32))
		want := int32(bits.TrailingZeros32(uint32(n)))
		if n == 0 {
			want = -1
		}
		if got := BSF32(n); got != want {
			t.Fatalf("BSF32(%#x) = %d, want %d", uint32(n), got, want)
		}
	}
}

var bsf32Sink int32

func BenchmarkBSF32(b *testing.B) {
	for i := 0; i < b.N; i++ {
		bsf32Sink = BSF32(int32(i) | 1<<16)
	}
}
